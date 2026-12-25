package laravelcamt_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-camt"
	"github.com/bowerbird-si/laravel-go-camt/laravelcamt"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"go.laravel.com/webtest"
)

const sampleCamt053 = `<?xml version="1.0" encoding="UTF-8"?>
<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.02">
  <BkToCstmrStmt>
    <GrpHdr>
      <MsgId>MSG-UPLOAD-0001</MsgId>
      <CreDtTm>2026-03-10T10:00:00Z</CreDtTm>
    </GrpHdr>
    <Stmt>
      <Id>STMT-UPLOAD-0001</Id>
      <CreDtTm>2026-03-10T10:00:00Z</CreDtTm>
      <Acct>
        <Id>
          <Othr>
            <Id>ACCT-0001</Id>
          </Othr>
        </Id>
      </Acct>
      <Bal>
        <Tp><CdOrPrtry><Cd>OPBD</Cd></CdOrPrtry></Tp>
        <Amt Ccy="EUR">0.00</Amt>
        <CdtDbtInd>CRDT</CdtDbtInd>
        <Dt><Dt>2026-03-09</Dt></Dt>
      </Bal>
      <Ntry>
        <Amt Ccy="EUR">42.10</Amt>
        <CdtDbtInd>CRDT</CdtDbtInd>
        <Sts>BOOK</Sts>
        <BkTxCd/>
      </Ntry>
    </Stmt>
  </BkToCstmrStmt>
</Document>`

func ExampleNew() {
	limits := camt.DefaultLimits()
	limits.MaxBytes = 4 << 20
	_ = laravel.Options{
		Packages: []laravel.Package{
			laravelcamt.New(laravelcamt.Config{
				Limits: &limits,
			}),
		},
	}
}

func importStatement(r *web.Request) *web.Response {
	var form struct {
		Statement *web.Upload `json:"statement"`
	}
	if err := r.BindInto(&form); err != nil {
		return web.Fail(err)
	}
	importer := laravelcamt.From(r)
	msg, err := importer.ParseUpload(form.Statement)
	if errors.Is(err, camt.ErrInputTooLarge) {
		return web.JSON(nil).WithStatus(http.StatusRequestEntityTooLarge)
	}
	if err != nil {
		return web.JSON(nil).WithStatus(http.StatusUnprocessableEntity)
	}
	entries := msg.AllEntries()
	return web.JSON(map[string]any{
		"format":  msg.MessageFormat.MsgID(),
		"records": len(msg.Records),
		"entries": len(entries),
		"amount":  entries[0].Amount.DecimalString(),
	})
}

func TestUploadUsesConfiguredLimitsAndRejectsUnsafeXML(t *testing.T) {
	limits := camt.DefaultLimits()
	limits.MaxBytes = uint64(len(sampleCamt053))

	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{
			laravelcamt.New(laravelcamt.Config{
				Formats: []camt.Format{camt.FormatCamt053V02},
				Limits:  &limits,
			}),
		},
		Routes: laravel.Routes{
			API: func(route *routing.Router, _ *config.Config) {
				route.Post("/camt/import", importStatement)
			},
		},
	})

	client.Upload("/api/camt/import", nil, webtest.File{
		Field:   "statement",
		Name:    "statement.xml",
		Content: []byte(sampleCamt053),
	}).AssertOK().AssertJSON(map[string]any{
		"format":  "camt.053.001.02",
		"records": 1,
		"entries": 1,
		"amount":  "42.10",
	})

	client.Upload("/api/camt/import", nil, webtest.File{
		Field:   "statement",
		Name:    "oversized.xml",
		Content: make([]byte, len(sampleCamt053)+1),
	}).AssertStatus(http.StatusRequestEntityTooLarge)

	client.Upload("/api/camt/import", nil, webtest.File{
		Field:   "statement",
		Name:    "xxe.xml",
		Content: []byte(`<!DOCTYPE x [<!ENTITY a "b">]><Document/>`),
	}).AssertStatus(http.StatusUnprocessableEntity)
}

func TestZeroPackageAndErrorPaths(t *testing.T) {
	var zero laravelcamt.Package
	if err := zero.Register(nil); err == nil {
		t.Fatalf("Register(nil) = nil, want error")
	}

	var imp laravelcamt.Importer
	if _, err := imp.ParseUpload(nil); !errors.Is(err, camt.ErrIO) {
		t.Errorf("ParseUpload(nil) = %v, want ErrIO", err)
	}
	msg, err := imp.ParseString(sampleCamt053)
	if err != nil {
		t.Fatalf("ParseString failed: %v", err)
	}
	if len(msg.Records) != 1 {
		t.Fatalf("Records len = %d, want 1", len(msg.Records))
	}
	if _, err := imp.ParseBytes([]byte(sampleCamt053)); err != nil {
		t.Fatalf("ParseBytes failed: %v", err)
	}
	if _, err := imp.ParseReader(strings.NewReader(sampleCamt053)); err != nil {
		t.Fatalf("ParseReader failed: %v", err)
	}
}

// TestPartialLimitsInConfig pins that a Config may name one cap in Limits: the importer's reader
// keeps every other default, so a file is not refused as too large and the depth stays bounded.
func TestPartialLimitsInConfig(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{
			laravelcamt.New(laravelcamt.Config{Limits: &camt.Limits{MaxDepth: 64}}),
		},
		Routes: laravel.Routes{
			API: func(route *routing.Router, _ *config.Config) {
				route.Post("/camt/import", importStatement)
			},
		},
	})

	client.Upload("/api/camt/import", nil, webtest.File{
		Field:   "statement",
		Name:    "statement.xml",
		Content: []byte(sampleCamt053),
	}).AssertOK()

	deep := strings.Replace(sampleCamt053, "</BkToCstmrStmt>",
		strings.Repeat("<a>", 5000)+strings.Repeat("</a>", 5000)+"</BkToCstmrStmt>", 1)
	client.Upload("/api/camt/import", nil, webtest.File{
		Field:   "statement",
		Name:    "deep.xml",
		Content: []byte(deep),
	}).AssertStatus(http.StatusUnprocessableEntity)
}

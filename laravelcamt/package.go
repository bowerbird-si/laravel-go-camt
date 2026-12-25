// Package laravelcamt integrates the CAMT XML parser with Laravel for Go.
package laravelcamt

import (
	"context"
	"errors"
	"io"

	"github.com/bowerbird-si/laravel-go-camt"
	laravel "go.laravel.com"
	"go.laravel.com/web"
)

// Config configures the CAMT reader installed in a Laravel for Go application.
// All fields are optional; zero values use camt.NewReader defaults (all 12
// ISO 20022 CAMT formats, strict validation enabled, and camt.DefaultLimits()).
type Config struct {
	// Formats restricts the accepted CAMT formats. When empty, all 12 default formats are enabled.
	Formats []camt.Format
	// DisableStrictValidation disables structural validation (mirrors PHP Config::disableXsdValidation).
	DisableStrictValidation bool
	// Limits overrides the default XML size, depth, element, record, entry, and detail caps.
	// A field that is zero, or negative, keeps its default, as with camt.WithLimits.
	Limits *camt.Limits
	// DateLayout configures a custom Go time layout for decoding dates.
	DateLayout string
}

// Package installs the CAMT importer service into a Laravel for Go application.
// Its zero value uses default reader settings.
type Package struct {
	reader *camt.Reader
}

// New returns a Laravel package with the configured CAMT reader options.
func New(cfg Config) Package {
	var opts []camt.Option
	if len(cfg.Formats) > 0 {
		opts = append(opts, camt.WithFormats(cfg.Formats...))
	}
	if cfg.DisableStrictValidation {
		opts = append(opts, camt.WithoutXSDValidation())
	}
	if cfg.Limits != nil {
		opts = append(opts, camt.WithLimits(*cfg.Limits))
	}
	if cfg.DateLayout != "" {
		opts = append(opts, camt.WithDateLayout(cfg.DateLayout))
	}
	return Package{reader: camt.NewReader(opts...)}
}

// Register makes *Importer available to Laravel request handlers.
func (p Package) Register(app *laravel.Registrar) error {
	if app == nil {
		return errors.New("laravelcamt: registrar is nil")
	}
	reader := p.reader
	if reader == nil {
		reader = camt.NewReader()
	}
	app.Services(&Importer{reader: reader})
	return nil
}

// Importer exposes the configured CAMT reader to Laravel handlers and upload routes.
type Importer struct {
	reader *camt.Reader
}

// From resolves the application's CAMT importer from ctx.
// ctx must belong to a Laravel application with Package registered.
func From(ctx context.Context) *Importer { return laravel.ServicesOf[*Importer](ctx) }

// Reader returns the underlying framework-free CAMT reader.
func (i *Importer) Reader() *camt.Reader {
	if i == nil || i.reader == nil {
		return camt.NewReader()
	}
	return i.reader
}

// ParseUpload parses a Laravel-owned file upload into a CAMT Message,
// enforcing Limits.MaxBytes before reading the file stream. Call it before the
// request returns; the framework owns the temporary upload file.
func (i *Importer) ParseUpload(upload *web.Upload) (*camt.Message, error) {
	if upload == nil {
		return nil, camt.ErrIO
	}
	reader := i.Reader()
	if upload.Size > 0 && uint64(upload.Size) > reader.Limits().MaxBytes {
		return nil, camt.ErrInputTooLarge
	}
	file, err := upload.Open()
	if err != nil {
		return nil, camt.ErrIO
	}
	defer func() { _ = file.Close() }()
	return reader.ReadReader(file)
}

// ParseBytes parses an in-memory CAMT XML byte slice using the configured reader.
func (i *Importer) ParseBytes(data []byte) (*camt.Message, error) {
	return i.Reader().ReadBytes(data)
}

// ParseString parses a CAMT XML string using the configured reader.
func (i *Importer) ParseString(xmlText string) (*camt.Message, error) {
	return i.Reader().ReadString(xmlText)
}

// ParseReader parses a CAMT XML stream using the configured reader.
func (i *Importer) ParseReader(r io.Reader) (*camt.Message, error) {
	return i.Reader().ReadReader(r)
}

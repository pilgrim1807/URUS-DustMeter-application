package server

import (
	"fmt"
	"net/http"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/labstack/echo/v4"
	"github.com/pkg/errors"
	"github.com/samber/lo"

	"urus.city/projects/hardware/pull/tsdbregistry"
)

// RangeScalarReadingsRequest is the request for RangeScalarReadingsHandler.
type RangeScalarReadingsRequest struct {
	// Sink is an exposed sink's name.
	// Required.
	// URL-encode it, if it has non-URL-safe characters.
	Sink string `query:"sink" json:"sink"`
	// Channel is the name of a channel in an exposed sink.
	// Required.
	// URL-encode it, if it has non-URL-safe characters.
	Channel string `query:"channel" json:"channel"`

	// RangeReadingsRequest is the common time interval query params.
	RangeReadingsRequest
}

// Validate ...
func (req RangeScalarReadingsRequest) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.Sink, validation.Required),
		validation.Field(&req.Channel, validation.Required),
		validation.Field(&req.RangeReadingsRequest),
	)
}

// RangeScalarReadingsHandler returns data for a specific channel of a specific exposed sink.
//
// Mounted at: `/readings`
//
// For the query parameters see `RangeScalarReadingsRequest`.
func (srv *Server) RangeScalarReadingsHandler(c echo.Context) error {
	req := RangeScalarReadingsRequest{
		RangeReadingsRequest: RangeReadingsRequest{
			From: -1,
			To:   -1,
		},
	}
	if err := c.Bind(&req); err != nil {
		return err
	}

	if err := req.Validate(); err != nil {
		return echo.NewHTTPError(
			http.StatusBadRequest,
			fmt.Sprintf("invalid range query params: %v", err),
		)
	}

	srv.logger.Infof("serving request for scalar readings: %+v", req)

	db, dbExists := lo.Find(
		srv.cfg.ScalarDatabases,
		func(db tsdbregistry.ExposedTSDB[float64]) bool {
			return db.Params.Name == req.Sink
		})

	if !dbExists {
		return echo.NewHTTPError(
			http.StatusNotFound,
			fmt.Sprintf("sink with name '%v' is not exposed", req.Sink),
		)
	}

	rs, err := db.TSDB.RangeReadings(req.Channel, req.toTimestampMSRange())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "db error").
			SetInternal(errors.Wrapf(err, "range readings"))
	}

	respJSON, err := db.Params.TSSerializer.SerializeJSON(rs)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "serialization error").
			SetInternal(errors.Wrapf(err, "serialize json"))
	}

	return c.JSON(http.StatusOK, respJSON)
}

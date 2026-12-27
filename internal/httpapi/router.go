// Package httpapi composes the HTTP adapters of dictcore.
package httpapi

import (
	"net/http"

	carapi "github.com/petrovick-dev/dictcore/internal/httpapi/car"
	"github.com/petrovick-dev/dictcore/internal/httpapi/middleware"
)

// New returns the HTTP router without application logging.
func New(service carapi.Service) http.Handler {
	return NewWithLogger(service, nil)
}

// NewWithLogger composes resource routes and shared request logging.
func NewWithLogger(service carapi.Service, logger middleware.Logger) http.Handler {
	resources := carapi.New(service)
	return middleware.RequestLogger(resources.Routes(), logger)
}

// Keep these aliases at the composition boundary for callers that used the
// original httpapi package contracts.
type Service = carapi.Service
type Logger = middleware.Logger

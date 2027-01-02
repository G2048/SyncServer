package server

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

type Middleware = func(HttpHandler) HttpHandler

func LoggerMiddleware(next HttpHandler) HttpHandler {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := OnceWrapperNewResponseWriter(w)
		next(rw, r)

		trsp := time.Since(start).String()
		slog.Info(fmt.Sprintf(
			"%s %s - %s %s %s %d",
			trsp, r.RemoteAddr, r.Method, r.Proto, r.RequestURI, rw.StatusCode,
		))
	}
}

func HeaderMiddleware(next HttpHandler) HttpHandler {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := OnceWrapperNewResponseWriter(w)
		next(rw, r)

		rw.Headers["X-Response-Time"] = time.Since(start).String()
		// rw.StatusCode = 212
		slog.Debug(fmt.Sprintf("StatusCode from Middleware: %d", rw.StatusCode))
	}
}

func ValidateRequestEndpoint[T any](handler EndpointHandler) HttpHandler {
	var validReq T
	var httpErr ErrorResponser
	var err error
	return func(w http.ResponseWriter, r *http.Request) {
		httpErr = ValidationRequest(r, &validReq)
		if httpErr != nil {
			httpErr.WriteResponse(w)
			return
		}

		err = handler(w, r)
		// TODO: change to [e.Request]
		// if resp, ok := errors.AsType[*HttpError[any]](err); ok {
		// 	resp.WriteResponse(w)
		// }

		if err != nil {
			slog.Error(err.Error())
			// TODO: Заменить на более общий ответ.
			NewStatusInternalServerError[T](err.Error(), validReq).WriteResponse(w)
			return
		}
	}
}

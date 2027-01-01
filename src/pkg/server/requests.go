package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"reflect"
	"strings"
)

type Request[T any] struct {
	Details T      `json:",embed"`
	Payload []byte `json:"payload"`
}

func (r Request[T]) String() string {
	s, err := json.Marshal(r)
	if err != nil {
		slog.Error(err.Error())
	}
	return string(s)
}

// Validation 4xx
// Главным обрзом, изменения, для создания интерфейса Responser interface
// состоят в том, что есть NewStatusUnprocessableEntity() - где возвращаемый тип T
// уже строго определен, а значит, там где требуется возврат или NewResponse[T](200, expReq)
// или NewStatusUnprocessableEntity(), то есть 200 или 422 (успех или неуспех), то
// возникнет несовместимость возвращаемых типов функции, а именно: неопределенного *Response[T]
// и строго определенного *Response[UnprocessableEntityDetails].
// В go нельзя указать что-то вроде: func() (T|struct{}) - вернуть или тип T или struct{}
// Но, возможно указать интерфейс, общий для всех типов T...
func validationJson(rc io.Reader, expReq any) (int, error) {
	dec := json.NewDecoder(rc)
	dec.DisallowUnknownFields()
	err := dec.Decode(expReq)
	if err != nil {
		slog.Debug(fmt.Sprintf("%#v", err))
		// 400
		if errors.Is(err, io.EOF) {
			return 400, errors.New("Body Must not be empty")
		}
		if errors.Is(err, io.ErrUnexpectedEOF) {
			return 400, errors.New("Not a valid json")
		}

		//422
		//unknow field
		if strings.HasPrefix(err.Error(), "json: unknown field ") {
			slog.Warn("UNKNOWN FIELD!")
			return 422, err
		}
		// if _, ok := errors.AsType[*jsonV2.SemanticError](err); ok {
		// 	slog.Warn("UNKNOW FIELD!")
		// 	return 422, err
		// }
	}
	// 400
	if dec.More() {
		return 400, errors.New("Must be only one json")
	}

	// 400 "{}" - empty json
	v := reflect.ValueOf(expReq)
	if v.Kind() == reflect.Pointer && v.Elem().IsZero() {
		return 400, errors.New("json object must not be empty")
	}
	return 0, nil
}

func ValidationRequest(r *http.Request, req any) ErrorResponser {
	var err error
	var buf bytes.Buffer
	var resp ErrorResponser

	bodyTee := io.TeeReader(r.Body, &buf)

	statusCode, err := validationJson(bodyTee, req)
	if err != nil {
		resp = NewStatusBadRequest[struct{}](err.Error())
		if statusCode == 422 {
			body, _ := io.ReadAll(bodyTee)
			resp = NewStatusUnprocessableEntity(err.Error(), string(body), req)
		}
	}
	return resp
}

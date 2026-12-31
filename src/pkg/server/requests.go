package server

import (
	"encoding/json"
	jsonV2 "encoding/json/v2"
	"errors"
	"io"
	"log/slog"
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
func ValidationJson(rc io.ReadCloser, expReq any) (error, int) {
	dec := json.NewDecoder(rc)
	// dec.DisallowUnknownFields()
	err := dec.Decode(expReq)
	if err != nil {
		// 400
		if errors.Is(err, io.EOF) {
			return errors.New("Body Must not be empty"), 400
		}
		if errors.Is(err, io.ErrUnexpectedEOF) {
			return errors.New("Not a valid json"), 400
		}
		//422 unknow field
		if _, ok := errors.AsType[*jsonV2.SemanticError](err); ok {
			rec, _ := io.ReadAll(rc)
			return NewStatusUnprocessableEntity(err.Error(), rec, expReq), 422
		}
	}
	if dec.More() {
		return errors.New("Must be only one json"), 400
	}
	return nil, 200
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
func ValidationRequest(rc io.ReadCloser, statusCode int, expReq any) Responser { // TODO: заменить на Request
	// var resp Responser = nil
	// expReq := recReq.Details

	// 400
	// reader := strings.NewReader(fix.values)
	// dec := jsontext.NewDecoder(r.Body, json.RejectUnknownMembers(true))
	// err := json.UnmarshalDecode(dec, &resp)

	dec := json.NewDecoder(rc)
	dec.DisallowUnknownFields()
	err := dec.Decode(expReq)
	if err != nil {
		// 400
		if errors.Is(err, io.EOF) {
			return NewStatusBadRequest[any]("Body Must not be empty")
		}
		if errors.Is(err, io.ErrUnexpectedEOF) {
			return NewStatusBadRequest[any]("Not valid json")
		}
		// return NewStatusUnprocessableEntity(err.Error(), rc, expReq)

		//422
		//unknow field
		if _, ok := errors.AsType[*jsonV2.SemanticError](err); ok {
			rec, _ := io.ReadAll(rc)
			return NewStatusUnprocessableEntity(err.Error(), rec, expReq)
		}
	}
	// 400
	if dec.More() {
		return NewStatusBadRequest[any]("Must be only one json")
	}
	return NewResponse(statusCode, expReq)
}

package server

import (
	"encoding/json"
	jsonV2 "encoding/json/v2"
	"errors"
	"io"
	"strings"
	"testing"
)

type TestResponse struct {
	Status string `json:"status"`
}
type fixture struct {
	resp       *TestResponse
	values     string
	expValue   string
	expFail    bool
	expError   error
	checkError func(error) bool
}

func fixtures() []fixture {
	return []fixture{
		fixture{
			resp:     &TestResponse{},
			values:   `{"status": "ok"}`,
			expValue: "ok",
			expFail:  false,
			expError: nil,
		},
		fixture{
			resp:     &TestResponse{},
			values:   `{"status": "ok"`,
			expValue: "",
			expFail:  true,
			expError: io.ErrUnexpectedEOF,
		},
		fixture{
			resp:     &TestResponse{},
			values:   "",
			expValue: "",
			expFail:  true,
			expError: io.EOF,
		},
		fixture{
			resp:     &TestResponse{},
			values:   `{"ffff": "ok"}`,
			expValue: "",
			expFail:  true,
			expError: nil,
			checkError: func(err error) bool {
				_, ok := errors.AsType[*jsonV2.SemanticError](err)
				return ok
			},
		},
	}
}

func checkFail(t *testing.T, fix fixture, err error) {
	// 1. Unexpected error
	if !fix.expFail {
		if err != nil {
			t.Logf("Unexpected error: %v", err)
		}
		return
	}
	// // 2. The error was expected, but it did not occur.
	// if err == nil {
	// 	t.Logf("fixture: %#v", fix)
	// 	t.Errorf("Expected error (%v), but got nil", fix.expError)
	// 	return
	// }
	// 3. Expected error
	var matched bool
	if fix.checkError != nil {
		matched = fix.checkError(err) // предполагаем, что checkError возвращает true, если ошибка правильная
	} else if fix.expError != nil {
		matched = errors.Is(err, fix.expError)
	} else {
		matched = true // ожидали любую ошибку (expFail: true, без конкретной expError)
	}

	if !matched {
		t.Logf("fixture: %#v", fix)
		t.Errorf("Expecting Error: `%v`; Received Error: `%v`", fix.expError, err)
	}
}
func checkValue(t *testing.T, fix fixture) {
	if fix.resp.Status != fix.expValue {
		t.Logf("Expecting value: `%s` Received value: `%s`", fix.resp.Status, fix.expValue)
		t.Logf("Fixture: %#v", fix)
		t.Fail()
	}
}
func TestJsonEncode(t *testing.T) {
	for _, fix := range fixtures() {
		resp := fix.resp
		reader := strings.NewReader(fix.values)

		// dec := jsontext.NewDecoder(reader, json.RejectUnknownMembers(true))
		// err := json.UnmarshalDecode(dec, &resp)
		dec := json.NewDecoder(reader)
		err := dec.Decode(&resp)
		t.Logf("%#v", err)
		// err := dec.Decode(fix.resp)
		// if err != io.EOF {
		// }
		checkFail(t, fix, err)
		checkValue(t, fix)
		t.Log(fix.resp)
	}
}

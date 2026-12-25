package blnkgo_test

import (
	"testing"

	blnkgo "github.com/blnkfinance/blnk-go"
)

func TestParseApiErrorBody_CodeWithoutMessage(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		wantMessage string
	}{
		{"code only", `{"error_detail":{"code":"TXN_NOT_FOUND"}}`, ""},
		{"message from error", `{"error":"not found","error_detail":{"code":"TXN_NOT_FOUND"}}`, "not found"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, detail := blnkgo.ParseApiErrorBody([]byte(tt.body))
			if detail == nil {
				t.Fatal("error detail was dropped")
			}
			if detail.Code != blnkgo.ErrorCodeTxnNotFound {
				t.Errorf("code = %q, want %q", detail.Code, blnkgo.ErrorCodeTxnNotFound)
			}
			if detail.Message != tt.wantMessage {
				t.Errorf("message = %q, want %q", detail.Message, tt.wantMessage)
			}
		})
	}
}
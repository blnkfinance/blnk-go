package blnkgo_test

import (
	"net/url"
	"testing"

	blnkgo "github.com/blnkfinance/blnk-go"
)

func TestWithLogger_NilDoesNotPanic(t *testing.T) {
	u, _ := url.Parse("http://127.0.0.1:1/")
	key := "test"
	client := blnkgo.NewClient(u, &key, blnkgo.WithLogger(nil))

	if _, _, err := client.Transaction.Get("txn_1"); err == nil {
		t.Fatal("expected a connection error")
	}
}

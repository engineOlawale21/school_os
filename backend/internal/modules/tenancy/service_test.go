package tenancy

import (
	"encoding/base64"
	"testing"
)

func TestPagination(t *testing.T) {
	for _, n := range []string{"0", "-1", "101", "nope", "999999999999999999999"} {
		if _, err := ParseQuery(n, ""); err == nil {
			t.Fatalf("accepted limit %s", n)
		}
	}
	for _, c := range []string{"bad", base64.RawURLEncoding.EncodeToString([]byte("not-a-uuid---------------------------"))} {
		if _, err := ParseQuery("", c); err == nil {
			t.Fatal("accepted cursor")
		}
	}
	q, err := ParseQuery("", "")
	if err != nil || q.Limit != 20 {
		t.Fatal(q, err)
	}
	id := "10000000-0000-0000-0000-000000000001"
	q, err = ParseQuery("100", base64.RawURLEncoding.EncodeToString([]byte(id)))
	if err != nil || q.After != id {
		t.Fatal(q, err)
	}
}

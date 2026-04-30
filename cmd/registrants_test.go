package cmd

import "testing"

func TestRegistrantRequestFromBody_RequiresDocumentedFields(t *testing.T) {
	_, err := registrantRequestFromBody(map[string]interface{}{
		"email":      "ada@example.com",
		"first_name": "Ada",
	})
	if err == nil {
		t.Fatal("expected missing last_name error")
	}
}

func TestRegistrantRequestFromBody_PreservesCustomFields(t *testing.T) {
	customFields := []interface{}{
		map[string]interface{}{"label": "Company", "value": "Acme"},
	}
	req, err := registrantRequestFromBody(map[string]interface{}{
		"email":         "ada@example.com",
		"first_name":    "Ada",
		"last_name":     "Lovelace",
		"custom_fields": customFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if req.Email != "ada@example.com" || req.FirstName != "Ada" || req.LastName != "Lovelace" {
		t.Errorf("unexpected request: %+v", req)
	}
	if req.CustomFields == nil {
		t.Fatal("expected custom fields to be preserved")
	}
}

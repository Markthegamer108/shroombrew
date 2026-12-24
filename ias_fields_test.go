package main

import (
	"strings"
	"testing"
)

// The IAS field log names fields and value lengths, never the values.
func TestRequestFieldShapeHidesValues(t *testing.T) {
	body := `<?xml version="1.0"?><soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ias="urn:ias.wsapi.broadon.com"><soapenv:Body><ias:Register>` +
		`<ias:Version>2.0</ias:Version><ias:DeviceId>4444823153</ias:DeviceId><ias:MessageId>1</ias:MessageId><ias:Region>USA</ias:Region><ias:Country>US</ias:Country><ias:Language>en</ias:Language><ias:SerialNumber>LU123456789</ias:SerialNumber>` +
		`</ias:Register></soapenv:Body></soapenv:Envelope>`
	e, err := NewEnvelope("ias", "Register", []byte(body))
	if err != nil {
		t.Fatal(err)
	}
	got := requestFieldShape(e)
	if !strings.Contains(got, "SerialNumber(11)") || strings.Contains(got, "LU123456789") {
		t.Fatalf("field shape = %q", got)
	}
}

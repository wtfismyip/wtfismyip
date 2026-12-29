package main

import (
	"bytes"
	xmlpkg "encoding/xml"
	"testing"
	"text/template"
)

func TestXMLResponseEscapesText(t *testing.T) {
	tmpl, err := template.ParseFiles("static/static/xml.template")
	if err != nil {
		t.Fatal(err)
	}
	input := wtfResponse{
		ISP:      "AT&T <Network>",
		Geo:      "Trinidad & Tobago",
		Hostname: "one & two",
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, input); err != nil {
		t.Fatal(err)
	}
	var got struct {
		ISP      string `xml:"your-fucking-isp"`
		Geo      string `xml:"your-fucking-location"`
		Hostname string `xml:"your-fucking-hostname"`
	}
	if err := xmlpkg.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.ISP != input.ISP || got.Geo != input.Geo || got.Hostname != input.Hostname {
		t.Fatalf("unexpected decoded response: %+v", got)
	}
}

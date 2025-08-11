package cbr

import (
	"encoding/xml"
	"strconv"
	"strings"
)

type ValCurs struct {
	XMLName xml.Name `xml:"ValCurs"`

	Valutes []Valute `xml:"Valute"`
}

type Valute struct {
	ID        string `xml:"ID,attr"`
	NumCode   int    `xml:"NumCode"`
	CharCode  string `xml:"CharCode"`
	Nominal   int    `xml:"Nominal"`
	Name      string `xml:"Name"`
	Value     string `xml:"Value"`
	VunitRate string `xml:"VunitRate"`
}

func (v Valute) ValueAsFloat() (float64, error) {
	s := strings.ReplaceAll(strings.TrimSpace(v.Value), ",", ".")
	return strconv.ParseFloat(s, 64)
}

func (v Valute) VunitRateAsFloat() (float64, error) {
	s := strings.ReplaceAll(strings.TrimSpace(v.VunitRate), ",", ".")
	return strconv.ParseFloat(s, 64)
}

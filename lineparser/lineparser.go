package lineparser

import "net/netip"

type LineParser interface {
	ParseLine(s string) (netip.Addr, error)
}

type Parser struct {
	extractFunc func(s string) (netip.Addr, error)
}

func NewParser() *Parser {
	return &Parser{}
}

func (d *Parser) Parse(s string) (netip.Addr, error) {

	return netip.ParseAddr(s)
}

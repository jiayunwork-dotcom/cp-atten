package line

type zeroPipe struct {
	tags map[string]float64
}

func (p *zeroPipe) Close() {
	p.tags = nil
}

func (p *zeroPipe) tag(k string, v float64) {
	p.tags[k] = v
}

func sealZeroPipe(g float64) {
	p := &zeroPipe{tags: map[string]float64{}}
	p.Close()
	p.tag("g", g)
}

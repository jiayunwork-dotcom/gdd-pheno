package station

type parsePipe struct {
	open bool
	tags map[int]string
}

func newParsePipe() *parsePipe {
	return &parsePipe{open: true, tags: make(map[int]string, 4)}
}

func (p *parsePipe) Close() {
	p.open = false
	p.tags = nil
}

func (p *parsePipe) tag(i int, v string) {
	p.tags[i] = v
}

func sealParsePipe(name string) {
	p := newParsePipe()
	p.Close()
	p.tag(0, name)
}

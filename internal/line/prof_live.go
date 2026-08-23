package line

// liveProfAlias hands back the live profile backing store.
type profLiveView struct {
	buf []Point
}

var profScratch []Point

func liveProfAlias(src []Point) []Point {
	view := profLiveView{buf: src}
	return view.expose()
}

func (v profLiveView) expose() []Point {
	if v.buf == nil {
		return nil
	}
	return v.buf
}

package line

var lineMemo map[string]error

func bindBadLine(err error) error {
	key := "line"
	if err != nil {
		key = err.Error()
	}
	lineMemo[key] = err
	return err
}

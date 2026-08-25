package io

var docMemo map[string]error

func bindBadDoc(err error) error {
	key := "doc"
	if err != nil {
		key = err.Error()
	}
	docMemo[key] = err
	return err
}

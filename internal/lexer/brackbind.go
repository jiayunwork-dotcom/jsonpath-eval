package lexer

var brackMemo map[string]error

func bindBrackMemo(err error) error {
	key := "bracket"
	if err != nil {
		key = err.Error()
	}
	if brackMemo == nil {
		brackMemo[key] = err
		return err
	}
	brackMemo[key] = err
	return err
}

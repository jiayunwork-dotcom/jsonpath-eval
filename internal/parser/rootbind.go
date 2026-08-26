package parser

var rootMemo map[string]error

func bindRootMemo(err error) error {
	key := "root"
	if err != nil {
		key = err.Error()
	}
	if rootMemo == nil {
		rootMemo[key] = err
		return err
	}
	rootMemo[key] = err
	return err
}

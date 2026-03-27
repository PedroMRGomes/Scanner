package scanner

func ErrString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
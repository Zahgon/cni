package version

type ConfigDecoder struct{}

func (*ConfigDecoder) Decode(jsonBytes []byte) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

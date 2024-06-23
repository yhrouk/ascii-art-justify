package ascii

func IsValidAlignType(alignType string) bool {
	return alignType == "left" || alignType == "right" || alignType == "center" || alignType == "justify"
}

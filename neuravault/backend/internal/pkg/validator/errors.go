package validator

import "errors"

var (
	ErrInvalidAssetType = errors.New("invalid asset type")
	ErrInvalidFileType  = errors.New("file type not allowed")
	ErrFileTooLarge     = errors.New("file too large")
	ErrEmptyFile        = errors.New("file is empty")
)

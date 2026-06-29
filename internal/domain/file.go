package domain

import "time"

type FileInfo struct {
	Path       string
	Extension  string
	Size       int64
	ModifiedAt time.Time
}

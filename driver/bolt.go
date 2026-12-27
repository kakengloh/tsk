package driver

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"go.etcd.io/bbolt"
)

func GetDataDir() (string, error) {
	dataroot := os.Getenv("XDG_DATA_HOME")

	if dataroot == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("$HOME directory not found: %w", err)
		}
		dataroot = filepath.Join(home, ".local", "share")
	}

	datadir := filepath.Join(dataroot, "tsk")
	err := os.MkdirAll(datadir, os.ModePerm)
	if err != nil {
		return "", fmt.Errorf("failed to create tsk under %s directory: %w", dataroot, err)
	}

	return datadir, nil
}

func NewBolt() (*bbolt.DB, error) {
	datadir, err := GetDataDir()
	if err != nil {
		return nil, err
	}

	path := filepath.Join(datadir, "bolt.db")

	return bbolt.Open(path, 0600, &bbolt.Options{Timeout: time.Second})
}

func RemoveBolt() error {
	datadir, err := GetDataDir()
	if err != nil {
		return err
	}

	return os.Remove(filepath.Join(datadir, "bolt.db"))
}

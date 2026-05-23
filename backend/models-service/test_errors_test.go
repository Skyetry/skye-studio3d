package main

import "errors"

var (
	errTestDatabase = errors.New("database error")
	errTestNotFound = errors.New("not found")
)

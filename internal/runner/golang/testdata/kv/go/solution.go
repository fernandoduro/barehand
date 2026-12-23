package main

import (
	"errors"
	"slices"
)

type DB struct{ m map[string]string }

func New() *DB { return &DB{m: map[string]string{}} }

func (d *DB) Set(k, v string) { d.m[k] = v }

func (d *DB) Get(k string) (string, bool) {
	v, ok := d.m[k]
	return v, ok
}

func (d *DB) MustGet(k string) (string, error) {
	v, ok := d.m[k]
	if !ok {
		return "", errors.New("missing")
	}
	return v, nil
}

func (d *DB) Keys() []string {
	keys := make([]string, 0, len(d.m))
	for k := range d.m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

type KV struct{ Key, Value string }

func Pair(p KV) string { return p.Key + "=" + p.Value }

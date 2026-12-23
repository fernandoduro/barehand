package main

type DB struct{}

func New() *DB { return &DB{} }

func (d *DB) Set(k, v string) {}

func (d *DB) Get(k string) (string, bool) { return "", false }

func (d *DB) MustGet(k string) (string, error) { return "", nil }

func (d *DB) Keys() []string { return nil }

type KV struct{ Key, Value string }

func Pair(p KV) string { return "" }

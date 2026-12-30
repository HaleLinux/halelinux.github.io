package main

import "path"

// release is the medium that can be had today. It is the only place to change when a new one comes out:
// the version, the button and the size on every page come from here. A newer Hale needs no change:
// assets/version.js puts its number in the place of this one.
var release = Release{
	Version:  "1.0.0",
	Stage:    "beta",
	Download: "https://haledata.memocpp.com/hale-1.0.0.iso",
	Size:     words{"2,01 GB", "2.01 GB"},
	Sum:      "8c914f67a011a139076f4fad43fdf62d6c349748965f3b22a1008c7b0582a3ed",
}

// Release says what is out.
type Release struct {
	Version  string
	Stage    string // "beta", or empty for a version without such a label
	Download string // address of the medium; the button appears once it is set
	Size     words
	Sum      string // SHA-256 of the medium
}

// File is the name of the medium. It has a number of its own, which can be older than the newest Hale.
func (r Release) File() string { return path.Base(r.Download) }

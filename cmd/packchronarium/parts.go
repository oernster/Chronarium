package main

import (
	"context"
	"regexp"

	shared "remarkablepro-common/infrastructure/sources"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/infrastructure/packed"
	"chronarium/internal/infrastructure/sources"
)

// articles holds every sentence of Wikipedia to its article's revision (FR-011).
func (p packer) articles(ctx context.Context) (string, error) {
	of, _ := sources.Passages(p.all)
	return p.Articles(ctx, of)
}

// book is a page of a scanned book, whose own page holds no words; the words of all of it are at
// another address, where a letter is misread here and there.
var book = regexp.MustCompile(`^https://archive\.org/details/(\w+)/page/.*$`)

// reading leaves out the site whose pages, those of the Smithsonian's museums, answer no program.
var reading = shared.Reading{Refuse: []string{"n2t.net"}, Misread: book.MatchString, At: func(address string) (string, error) {
	return book.ReplaceAllString(address, "https://archive.org/stream/$1/${1}_djvu.txt"), nil
}}

// pages holds every sentence of any other page to it (FR-011).
func (p packer) pages(ctx context.Context) (string, error) {
	_, of := sources.Passages(p.all)
	return p.Pages(ctx, of, reading)
}

// photographs makes the two pictures of each object and person that has one and takes away
// those of nothing (FR-020, FR-051).
func (p packer) photographs(ctx context.Context) (string, error) {
	return p.Photographs(ctx, canvas.Whole, packed.Photographs, sources.Shots(p.all))
}

// writeCredits writes who made what (FR-004).
func (p packer) writeCredits(context.Context) (string, error) {
	return p.WriteCredits(sources.Credits(p.all))
}

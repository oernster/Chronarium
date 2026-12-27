package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	shared "remarkablepro-common/infrastructure/sources"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/infrastructure/packed"
	"chronarium/internal/infrastructure/sources"
)

const (
	readable = 0o644
	// megabyte is a million bytes.
	megabyte = 1e6
)

// articles holds every sentence of Wikipedia to its article's revision (FR-011).
func (p packer) articles(ctx context.Context) (string, error) {
	of, _ := sources.Passages(p.all)
	if err := shared.Check(ctx, p.wiki, of); err != nil {
		return "", err
	}
	return fmt.Sprintf("%d sentences stand in their articles as they were read", shared.Sentences(of)), nil
}

// refuses is the site whose pages, those of the Smithsonian's museums, answer no program.
const refuses = "n2t.net"

// pages holds every sentence of any other page to it (FR-011). Told apart are those it cannot
// hold: of a page that answers no program, of a file whose words cannot be read here and of a
// scanned book, whose own text misreads a letter here and there. They are for an eye to read.
func (p packer) pages(ctx context.Context) (string, error) {
	_, of := sources.Passages(p.all)
	stand := 0
	var faults error
	var byEye []string
	for _, key := range slices.Sorted(maps.Keys(of)) {
		address := of[key].From.Address
		if strings.Contains(address, refuses) {
			byEye = append(byEye, of[key].Sentences...)
			continue
		}
		plain, err := p.page(ctx, textOf(address))
		if errors.Is(err, shared.ErrNoWords) {
			byEye = append(byEye, of[key].Sentences...)
			continue
		}
		if err != nil {
			faults = errors.Join(faults, fmt.Errorf("%s: %w", key, err))
			continue
		}
		for _, s := range of[key].Sentences {
			switch {
			case shared.Stands(plain, s):
				stand++
			case book.MatchString(address):
				byEye = append(byEye, s)
			default:
				faults = errors.Join(faults, fmt.Errorf("%s: %w: %s: %q", key, shared.ErrSource, address, s))
			}
		}
	}
	return fmt.Sprintf("%d sentences stand in their pages; %d are for an eye to read", stand, len(byEye)), faults
}

// book is a page of a scanned book, whose own page holds no words; the words of all of it are at
// another address.
var book = regexp.MustCompile(`^https://archive\.org/details/(\w+)/page/.*$`)

// textOf is where the words of an address are.
func textOf(address string) string {
	return book.ReplaceAllString(address, "https://archive.org/stream/$1/${1}_djvu.txt")
}

func (p packer) page(ctx context.Context, address string) (string, error) {
	body, err := p.from.Bytes(ctx, address)
	if err != nil {
		return "", err
	}
	return shared.Plain(body)
}

// photographs makes the two pictures of each object and person that has one and takes away
// those of nothing (FR-020, FR-051).
func (p packer) photographs(ctx context.Context) (string, error) {
	shots := sources.Shots(p.all)
	size, err := shared.Shoot(ctx, p.from, originals, canvas.Whole, filepath.Join(p.folder, packed.Photographs), shots)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d photographs made, %.1f MB", len(shots), float64(size)/megabyte), nil
}

// writeCredits writes who made what (FR-004).
func (p packer) writeCredits(context.Context) (string, error) {
	text := sources.Credits(p.all)
	return fmt.Sprintf("%s written, %d bytes", p.credits, len(text)), os.WriteFile(p.credits, []byte(text), readable)
}

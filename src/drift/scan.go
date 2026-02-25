package drift

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type File struct {
	Path string
	Size int64
	Hash string
}

type Row struct {
	Kind string
	Path string
	Size int64
}

type Stat struct {
	Left  string
	Right string
	Both  int
	Onlyl int
	Onlyr int
	Diff  int
	Skip  int
	Rows  []Row
}

func mapscan(root string) (map[string]File, int, error) {
	base, err := filepath.Abs(root)
	if err != nil {
		return nil, 0, err
	}
	list := make(map[string]File)
	skip := 0
	err = filepath.WalkDir(base, func(path string, dent fs.DirEntry, walk error) error {
		if walk != nil {
			skip++
			return nil
		}
		if dent.IsDir() {
			return nil
		}
		info, err := dent.Info()
		if err != nil {
			skip++
			return nil
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(base, path)
		if err != nil {
			skip++
			return nil
		}
		list[filepath.ToSlash(rel)] = File{Path: path, Size: info.Size()}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return list, skip, nil
}

func hash(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	item := sha256.New()
	if _, err := io.Copy(item, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(item.Sum(nil)), nil
}

func Scan(left string, right string, limit int) (Stat, error) {
	if limit < 1 {
		limit = 100
	}
	left, err := filepath.Abs(left)
	if err != nil {
		return Stat{}, err
	}
	right, err = filepath.Abs(right)
	if err != nil {
		return Stat{}, err
	}
	lmap, lskip, err := mapscan(left)
	if err != nil {
		return Stat{}, err
	}
	rmap, rskip, err := mapscan(right)
	if err != nil {
		return Stat{}, err
	}
	item := Stat{Left: left, Right: right, Skip: lskip + rskip, Rows: make([]Row, 0, limit)}
	keys := make([]string, 0, len(lmap)+len(rmap))
	seen := make(map[string]bool)
	for key := range lmap {
		if !seen[key] {
			seen[key] = true
			keys = append(keys, key)
		}
	}
	for key := range rmap {
		if !seen[key] {
			seen[key] = true
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	for _, key := range keys {
		left, lok := lmap[key]
		right, rok := rmap[key]
		switch {
		case lok && rok:
			item.Both++
			if left.Size != right.Size {
				item.Diff++
				if len(item.Rows) < limit {
					item.Rows = append(item.Rows, Row{Kind: "size", Path: key, Size: right.Size - left.Size})
				}
				continue
			}
			lhash, err := hash(left.Path)
			if err != nil {
				item.Skip++
				continue
			}
			rhash, err := hash(right.Path)
			if err != nil {
				item.Skip++
				continue
			}
			if lhash != rhash {
				item.Diff++
				if len(item.Rows) < limit {
					item.Rows = append(item.Rows, Row{Kind: "hash", Path: key, Size: left.Size})
				}
			}
		case lok:
			item.Onlyl++
			if len(item.Rows) < limit {
				item.Rows = append(item.Rows, Row{Kind: "onlyl", Path: key, Size: left.Size})
			}
		case rok:
			item.Onlyr++
			if len(item.Rows) < limit {
				item.Rows = append(item.Rows, Row{Kind: "onlyr", Path: key, Size: right.Size})
			}
		}
	}
	return item, nil
}

func View(item Stat) string {
	text := "left " + item.Left + "\n"
	text += "right " + item.Right + "\n"
	text += "both " + strconv.Itoa(item.Both) + "\n"
	text += "onlyl " + strconv.Itoa(item.Onlyl) + "\n"
	text += "onlyr " + strconv.Itoa(item.Onlyr) + "\n"
	text += "diff " + strconv.Itoa(item.Diff) + "\n"
	text += "skip " + strconv.Itoa(item.Skip) + "\n"
	text += "rows " + strconv.Itoa(len(item.Rows)) + "\n"
	if len(item.Rows) == 0 {
		text += "none\n"
		return text
	}
	for _, row := range item.Rows {
		text += row.Kind + " " + row.Path + " " + strconv.FormatInt(row.Size, 10) + "\n"
	}
	return text
}

func List(item Stat) string {
	if len(item.Rows) == 0 {
		return "none\n"
	}
	rows := make([]string, 0, len(item.Rows))
	for _, row := range item.Rows {
		rows = append(rows, row.Kind+" "+row.Path+" "+strconv.FormatInt(row.Size, 10))
	}
	return strings.Join(rows, "\n") + "\n"
}

//go:build ignore

package main

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
)

const gridScale = 1000

var recognizedCodes = map[string]string{
	"Somaliland":      "SO",
	"Northern Cyprus": "CY",
}

type feature struct {
	Properties struct {
		Admin   string `json:"ADMIN"`
		IsoA2EH string `json:"ISO_A2_EH"`
	} `json:"properties"`
	Geometry struct {
		Type        string          `json:"type"`
		Coordinates json.RawMessage `json:"coordinates"`
	} `json:"geometry"`
}

func main() {
	src, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	var collection struct {
		Features []feature `json:"features"`
	}
	if err := json.Unmarshal(src, &collection); err != nil {
		panic(err)
	}

	var out bytes.Buffer
	for _, f := range collection.Features {
		code := f.Properties.IsoA2EH
		if recognized, ok := recognizedCodes[f.Properties.Admin]; ok {
			code = recognized
		}
		if len(code) != 2 {
			fmt.Fprintf(os.Stderr, "skipped %s (%s)\n", f.Properties.Admin, code)
			continue
		}

		var polygons [][][][2]float64
		switch f.Geometry.Type {
		case "Polygon":
			var polygon [][][2]float64
			if err := json.Unmarshal(f.Geometry.Coordinates, &polygon); err != nil {
				panic(err)
			}
			polygons = [][][][2]float64{polygon}
		case "MultiPolygon":
			if err := json.Unmarshal(f.Geometry.Coordinates, &polygons); err != nil {
				panic(err)
			}
		default:
			panic(f.Geometry.Type)
		}

		minX, minY, maxX, maxY := int64(math.MaxInt64), int64(math.MaxInt64), int64(math.MinInt64), int64(math.MinInt64)
		var rings bytes.Buffer
		ringCount := 0
		for _, polygon := range polygons {
			for _, ring := range polygon {
				ringCount++
				rings.Write(binary.AppendUvarint(nil, uint64(len(ring))))
				var prevX, prevY int64
				for _, p := range ring {
					x, y := int64(math.Round(p[0]*gridScale)), int64(math.Round(p[1]*gridScale))
					minX, minY, maxX, maxY = min(minX, x), min(minY, y), max(maxX, x), max(maxY, y)
					rings.Write(binary.AppendVarint(nil, x-prevX))
					rings.Write(binary.AppendVarint(nil, y-prevY))
					prevX, prevY = x, y
				}
			}
		}

		body := binary.AppendUvarint(nil, uint64(ringCount))
		body = append(body, rings.Bytes()...)

		out.WriteString(code)
		for _, v := range []int64{minX, minY, maxX, maxY} {
			out.Write(binary.AppendVarint(nil, v))
		}
		out.Write(binary.AppendUvarint(nil, uint64(len(body))))
		out.Write(body)
	}

	var gz bytes.Buffer
	w, err := gzip.NewWriterLevel(&gz, gzip.BestCompression)
	if err != nil {
		panic(err)
	}
	if _, err := w.Write(out.Bytes()); err != nil {
		panic(err)
	}
	if err := w.Close(); err != nil {
		panic(err)
	}
	if err := os.WriteFile(os.Args[2], gz.Bytes(), 0o644); err != nil {
		panic(err)
	}
}

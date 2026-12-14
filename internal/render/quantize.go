package render

import (
	"image"
	"image/color"
	"math"
	"sort"
)

const lutSize = 32 * 32 * 32

type histBucket struct {
	count uint64
	rSum  uint64
	gSum  uint64
	bSum  uint64
	r5    uint8
	g5    uint8
	b5    uint8
}

// Histogram accumulates 5-bit RGB color frequencies for fast median-cut quantization.
type Histogram struct {
	buckets [lutSize]histBucket
}

// NewHistogram creates an empty 5-bit RGB histogram.
func NewHistogram() *Histogram {
	return &Histogram{}
}

// AddRGB adds a weighted RGB sample to the histogram.
func (h *Histogram) AddRGB(r, g, b uint8, weight uint64) {
	if weight == 0 {
		return
	}
	r5 := r >> 3
	g5 := g >> 3
	b5 := b >> 3
	idx := (int(r5) << 10) | (int(g5) << 5) | int(b5)
	bk := &h.buckets[idx]
	if bk.count == 0 {
		bk.r5 = r5
		bk.g5 = g5
		bk.b5 = b5
	}
	bk.count += weight
	bk.rSum += uint64(r) * weight
	bk.gSum += uint64(g) * weight
	bk.bSum += uint64(b) * weight
}

// AddRGBA samples pixels from an RGBA image at the given pixel stride (>= 1).
func (h *Histogram) AddRGBA(img *image.RGBA, step int) {
	if img == nil {
		return
	}
	if step < 1 {
		step = 1
	}
	bounds := img.Bounds()
	w := bounds.Dx()
	height := bounds.Dy()
	pix := img.Pix
	stride := img.Stride
	for y := 0; y < height; y += step {
		row := y * stride
		for x := 0; x < w; x += step {
			off := row + x*4
			r := pix[off]
			g := pix[off+1]
			b := pix[off+2]
			r5 := r >> 3
			g5 := g >> 3
			b5 := b >> 3
			idx := (int(r5) << 10) | (int(g5) << 5) | int(b5)
			bk := &h.buckets[idx]
			if bk.count == 0 {
				bk.r5 = r5
				bk.g5 = g5
				bk.b5 = b5
			}
			bk.count++
			bk.rSum += uint64(r)
			bk.gSum += uint64(g)
			bk.bSum += uint64(b)
		}
	}
}

type colorBox struct {
	start       int
	end         int
	totalWeight uint64
	rMin, rMax  uint8
	gMin, gMax  uint8
	bMin, bMax  uint8
	axis        int // 0=R, 1=G, 2=B
	score       float64
}

func makeColorBox(items []histBucket, start, end int) colorBox {
	box := colorBox{
		start: start,
		end:   end,
		rMin:  255, gMin: 255, bMin: 255,
	}
	for i := start; i < end; i++ {
		it := items[i]
		box.totalWeight += it.count
		if it.r5 < box.rMin {
			box.rMin = it.r5
		}
		if it.r5 > box.rMax {
			box.rMax = it.r5
		}
		if it.g5 < box.gMin {
			box.gMin = it.g5
		}
		if it.g5 > box.gMax {
			box.gMax = it.g5
		}
		if it.b5 < box.bMin {
			box.bMin = it.b5
		}
		if it.b5 > box.bMax {
			box.bMax = it.b5
		}
	}
	// Weight ranges perceptually (green slightly more sensitive than red/blue).
	rRange := int(box.rMax-box.rMin) * 2
	gRange := int(box.gMax-box.gMin) * 3
	bRange := int(box.bMax-box.bMin) * 2
	maxRange := rRange
	box.axis = 0
	if gRange >= maxRange {
		maxRange = gRange
		box.axis = 1
	}
	if bRange > maxRange {
		maxRange = bRange
		box.axis = 2
	}
	if end-start > 1 && maxRange > 0 {
		// Sqrt-weighted priority preserves both smooth gradients and small bright accent glyphs.
		box.score = float64(maxRange) * math.Sqrt(float64(box.totalWeight))
	}
	return box
}

// Quantizer maps 24-bit RGB pixels to a <=256-color palette via a lazy 5-bit RGB LUT.
//
// Quantizer lazily mutates its internal lut cache inside Index (and therefore QuantizeRGBA)
// and is NOT safe for concurrent calls across goroutines without external synchronization.
type Quantizer struct {
	Palette color.Palette
	palRGB  [][3]int32
	lut     [lutSize]int16
}

// BuildQuantizer runs median-cut quantization on the histogram to build up to maxColors (1..256) entries.
func (h *Histogram) BuildQuantizer(maxColors int) *Quantizer {
	if maxColors <= 0 || maxColors > 256 {
		maxColors = 256
	}

	items := make([]histBucket, 0, 2048)
	for i := range h.buckets {
		if h.buckets[i].count > 0 {
			items = append(items, h.buckets[i])
		}
	}

	var pal color.Palette
	if len(items) == 0 {
		pal = color.Palette{color.RGBA{R: 0, G: 0, B: 0, A: 255}}
	} else if len(items) <= maxColors {
		pal = make(color.Palette, len(items))
		for i, it := range items {
			pal[i] = color.RGBA{
				R: uint8((it.rSum + it.count/2) / it.count),
				G: uint8((it.gSum + it.count/2) / it.count),
				B: uint8((it.bSum + it.count/2) / it.count),
				A: 255,
			}
		}
	} else {
		boxes := make([]colorBox, 1, maxColors)
		boxes[0] = makeColorBox(items, 0, len(items))

		for len(boxes) < maxColors {
			bestIdx := -1
			bestScore := -1.0
			for i := range boxes {
				if boxes[i].end-boxes[i].start > 1 && boxes[i].score > bestScore {
					bestScore = boxes[i].score
					bestIdx = i
				}
			}
			if bestIdx < 0 || bestScore <= 0 {
				break
			}

			box := boxes[bestIdx]
			sub := items[box.start:box.end]
			switch box.axis {
			case 0:
				sort.Slice(sub, func(i, j int) bool { return sub[i].r5 < sub[j].r5 })
			case 1:
				sort.Slice(sub, func(i, j int) bool { return sub[i].g5 < sub[j].g5 })
			default:
				sort.Slice(sub, func(i, j int) bool { return sub[i].b5 < sub[j].b5 })
			}

			halfWeight := box.totalWeight / 2
			var acc uint64
			mid := box.start + 1
			for i := box.start; i < box.end-1; i++ {
				acc += items[i].count
				mid = i + 1
				if acc >= halfWeight {
					break
				}
			}
			if mid <= box.start {
				mid = box.start + 1
			}
			if mid >= box.end {
				mid = box.end - 1
			}

			left := makeColorBox(items, box.start, mid)
			right := makeColorBox(items, mid, box.end)
			boxes[bestIdx] = left
			boxes = append(boxes, right)
		}

		pal = make(color.Palette, len(boxes))
		for i, box := range boxes {
			var rSum, gSum, bSum, total uint64
			for j := box.start; j < box.end; j++ {
				it := items[j]
				rSum += it.rSum
				gSum += it.gSum
				bSum += it.bSum
				total += it.count
			}
			if total == 0 {
				pal[i] = color.RGBA{A: 255}
			} else {
				pal[i] = color.RGBA{
					R: uint8((rSum + total/2) / total),
					G: uint8((gSum + total/2) / total),
					B: uint8((bSum + total/2) / total),
					A: 255,
				}
			}
		}
	}

	return newQuantizerFromPalette(pal)
}

func newQuantizerFromPalette(pal color.Palette) *Quantizer {
	q := &Quantizer{
		Palette: pal,
		palRGB:  make([][3]int32, len(pal)),
	}
	for i, c := range pal {
		rgba := color.RGBAModel.Convert(c).(color.RGBA)
		q.palRGB[i] = [3]int32{int32(rgba.R), int32(rgba.G), int32(rgba.B)}
	}
	for i := range q.lut {
		q.lut[i] = -1
	}
	return q
}

// Index returns the nearest palette index for (r, g, b) using the cached 5-bit RGB LUT.
func (q *Quantizer) Index(r, g, b uint8) uint8 {
	key := (int(r>>3) << 10) | (int(g>>3) << 5) | int(b>>3)
	if idx := q.lut[key]; idx >= 0 {
		return uint8(idx)
	}
	// Evaluate distance from the center of the 5-bit cube so cached lookups are balanced.
	cr := int32((r & 0xF8) | 4)
	cg := int32((g & 0xF8) | 4)
	cb := int32((b & 0xF8) | 4)

	bestIdx := 0
	bestDist := int32(math.MaxInt32)
	for i, pc := range q.palRGB {
		dr := cr - pc[0]
		dg := cg - pc[1]
		db := cb - pc[2]
		dist := 2*dr*dr + 4*dg*dg + 3*db*db
		if dist < bestDist {
			bestDist = dist
			bestIdx = i
			if dist == 0 {
				break
			}
		}
	}
	q.lut[key] = int16(bestIdx)
	return uint8(bestIdx)
}

// QuantizeRGBA maps an entire RGBA image into an *image.Paletted using q.
func (q *Quantizer) QuantizeRGBA(src *image.RGBA) *image.Paletted {
	bounds := src.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()
	dst := image.NewPaletted(image.Rect(0, 0, w, h), q.Palette)
	srcPix := src.Pix
	srcStride := src.Stride
	dstPix := dst.Pix
	for y := 0; y < h; y++ {
		sOff := y * srcStride
		dOff := y * w
		for x := 0; x < w; x++ {
			dstPix[dOff+x] = q.Index(srcPix[sOff], srcPix[sOff+1], srcPix[sOff+2])
			sOff += 4
		}
	}
	return dst
}

// QuantizeImage builds a median-cut palette up to maxColors and quantizes src in one step.
func QuantizeImage(src *image.RGBA, maxColors int) *image.Paletted {
	h := NewHistogram()
	h.AddRGBA(src, 1)
	q := h.BuildQuantizer(maxColors)
	return q.QuantizeRGBA(src)
}

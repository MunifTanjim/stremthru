package stremio_transformer

import (
	"sort"
	"strconv"
	"strings"

	"github.com/MunifTanjim/stremthru/internal/util"
)

type StreamSortableField string

const (
	StreamSortableFieldResolution StreamSortableField = "resolution"
	StreamSortableFieldQuality    StreamSortableField = "quality"
	StreamSortableFieldSize       StreamSortableField = "size"
	StreamSortableFieldHDR        StreamSortableField = "hdr"
)

type StreamSortable interface {
	GetQuality() string
	GetResolution() string
	GetSize() string
	GetHDR() string
	IsSortable() bool
}

func getQualityRank(input string) int64 {
	quality := strings.ToLower(input)

	if strings.Contains(quality, "remux") {
		return 100
	}
	if strings.Contains(quality, "mux") {
		return 99
	}

	if strings.Contains(quality, "bluray") {
		return 98
	}

	if strings.Contains(quality, "web") {
		if strings.Contains(quality, "dl") {
			return 89
		}
		if strings.Contains(quality, "rip") {
			return 85
		}
		return 80
	}

	if strings.Contains(quality, "br") {
		return 96
	}
	if strings.Contains(quality, "bd") {
		return 94
	}
	if strings.Contains(quality, "uhd") {
		return 92
	}

	if strings.Contains(quality, "hd") {
		if strings.Contains(quality, "rip") {
			return 79
		}
		return 75
	}

	if strings.Contains(quality, "dvd") {
		return 60
	}

	if strings.Contains(quality, "sat") {
		return 59
	}
	if strings.Contains(quality, "tv") {
		return 57
	}
	if strings.Contains(quality, "ppv") {
		return 55
	}

	if strings.Contains(quality, "cam") {
		return 40
	}
	if strings.Contains(quality, "tele") {
		return 30
	}
	if strings.Contains(quality, "scr") {
		return 20
	}
	return 0
}

func getResolutionRank(input string) int64 {
	if strings.HasSuffix(input, "p") {
		if resolution, err := strconv.Atoi(input[:len(input)-1]); err == nil {
			return int64(resolution)
		}
	}
	if strings.HasSuffix(input, "k") {
		if resolution, err := strconv.Atoi(input[:len(input)-1]); err == nil {
			return int64(resolution * 1000)
		}
	}
	return 0
}

func getSizeRank(input string) int64 {
	return util.ToBytes(input)
}

func getHDRRank(input string) int64 {
	return int64(len(input))
}

func getFieldRank(str StreamSortable, field StreamSortableField) int64 {
	switch field {
	case StreamSortableFieldResolution:
		return getResolutionRank(str.GetResolution())
	case StreamSortableFieldQuality:
		return getQualityRank(str.GetQuality())
	case StreamSortableFieldSize:
		return getSizeRank(str.GetSize())
	case StreamSortableFieldHDR:
		return getHDRRank(str.GetHDR())
	default:
		panic("Unsupported field for sorting")
	}
}

type StreamSorterConfig struct {
	Field StreamSortableField
	Desc  bool
}

func parseSortConfig(config string) []StreamSorterConfig {
	sortConfigs := []StreamSorterConfig{}
	for part := range strings.SplitSeq(config, ",") {
		part = strings.TrimSpace(part)
		desc := strings.HasPrefix(part, "-")
		field := StreamSortableField(strings.TrimPrefix(part, "-"))
		switch field {
		case StreamSortableFieldResolution, StreamSortableFieldQuality, StreamSortableFieldSize, StreamSortableFieldHDR:
			sortConfigs = append(sortConfigs, StreamSorterConfig{Field: field, Desc: desc})
		}
	}
	return sortConfigs
}

// streamSorter sorts items by rank keys computed once per item: keys holds
// len(config) ranks per item, and sortable mirrors IsSortable. Swap keeps
// items, keys and sortable aligned.
type streamSorter[T StreamSortable] struct {
	items    []T
	sortable []bool
	keys     []int64
	config   []StreamSorterConfig
}

func newStreamSorter[T StreamSortable](items []T, config []StreamSorterConfig) streamSorter[T] {
	n := len(config)
	ss := streamSorter[T]{
		items:    items,
		sortable: make([]bool, len(items)),
		keys:     make([]int64, len(items)*n),
		config:   config,
	}
	for i := range items {
		if !items[i].IsSortable() {
			continue
		}
		ss.sortable[i] = true
		keys := ss.keys[i*n : (i+1)*n]
		for c := range config {
			keys[c] = getFieldRank(items[i], config[c].Field)
		}
	}
	return ss
}

func (ss streamSorter[StreamSortable]) Len() int {
	return len(ss.items)
}
func (ss streamSorter[StreamSortable]) Swap(i, j int) {
	ss.items[i], ss.items[j] = ss.items[j], ss.items[i]
	ss.sortable[i], ss.sortable[j] = ss.sortable[j], ss.sortable[i]
	n := len(ss.config)
	ki, kj := ss.keys[i*n:(i+1)*n], ss.keys[j*n:(j+1)*n]
	for c := range n {
		ki[c], kj[c] = kj[c], ki[c]
	}
}

func (ss streamSorter[StreamSortable]) Less(a, b int) bool {
	if !ss.sortable[b] {
		return true
	} else if !ss.sortable[a] {
		return false
	}

	n := len(ss.config)
	ka, kb := ss.keys[a*n:(a+1)*n], ss.keys[b*n:(b+1)*n]
	for c, config := range ss.config {
		va, vb := ka[c], kb[c]

		if va == vb {
			continue
		}

		if config.Desc {
			return va > vb
		}

		return va < vb
	}
	return false
}

const StreamDefaultSortConfig = "-resolution,-quality,-size"

func SortStreams[T StreamSortable](items []T, config string) {
	if config == "" {
		config = StreamDefaultSortConfig
	}

	sortConfigs := parseSortConfig(config)
	if len(sortConfigs) == 0 {
		return
	}
	if len(items) < 2 {
		return
	}
	sort.Stable(newStreamSorter(items, sortConfigs))
}

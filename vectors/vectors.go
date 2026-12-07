package vectors

import (
	"bufio"
	"encoding/binary"
	"io"
	"os"
)

const Dim = 384

// Load reads vectors.bin into a map: article id -> vector.
func Load(path string) (map[int64][]float32, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := bufio.NewReader(f)
	m := map[int64][]float32{}
	for {
		var id int64
		err := binary.Read(r, binary.LittleEndian, &id)
		if err == io.EOF {
			return m, nil
		}
		if err != nil {
			return nil, err
		}
		v := make([]float32, Dim)
		if err := binary.Read(r, binary.LittleEndian, v); err != nil {
			return nil, err
		}
		m[id] = v
	}
}

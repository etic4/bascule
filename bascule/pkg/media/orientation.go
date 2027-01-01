package media

import (
	"bufio"
	"encoding/binary"
	"errors"
	"image"
	"io"
	"os"

	"github.com/disintegration/imaging"
)

// A phone does not turn its photos: it writes in the EXIF data how to display
// them. Browsers follow it, so the variants, which have no EXIF data, must be
// upright.

func openImage(path string) (image.Image, error) {
	return imaging.Open(path, imaging.AutoOrientation(true))
}

// imageSize returns the size of an image as it is displayed. It only reads the
// start of the file; the size is zero if it is not an image.
func imageSize(path string) (width, height int) {
	file, err := os.Open(path)
	if err != nil {
		return 0, 0
	}
	defer file.Close()
	return readSize(file)
}

func readSize(file io.ReadSeeker) (width, height int) {
	config, format, err := image.DecodeConfig(file)
	if err != nil {
		return 0, 0
	}
	if _, err := file.Seek(0, io.SeekStart); format == "jpeg" && err == nil && isOnItsSide(file) {
		return config.Height, config.Width
	}
	return config.Width, config.Height
}

// isOnItsSide tells if a JPEG must be turned a quarter to be displayed: its EXIF
// orientation goes from 5 to 8.
func isOnItsSide(r io.Reader) bool {
	orientation, err := exifOrientation(bufio.NewReader(r))
	return err == nil && orientation >= 5 && orientation <= 8
}

var errNoOrientation = errors.New("pas d'orientation EXIF")

func exifOrientation(r io.Reader) (uint16, error) {
	var start [2]byte
	if _, err := io.ReadFull(r, start[:]); err != nil {
		return 0, err
	}
	for {
		var segment struct {
			Mark, Kind byte
			Size       uint16
		}
		if err := binary.Read(r, binary.BigEndian, &segment); err != nil {
			return 0, err
		}
		if segment.Mark != 0xff || segment.Kind == 0xda || segment.Size < 2 { // 0xda: the image itself
			return 0, errNoOrientation
		}
		data := make([]byte, segment.Size-2)
		if _, err := io.ReadFull(r, data); err != nil {
			return 0, err
		}
		if segment.Kind == 0xe1 && len(data) >= 14 && string(data[:6]) == "Exif\x00\x00" {
			return tiffOrientation(data[6:])
		}
	}
}

// tiffOrientation finds the tag 0x0112 in the first directory of EXIF data.
func tiffOrientation(data []byte) (uint16, error) {
	var order binary.ByteOrder = binary.BigEndian
	if string(data[:2]) == "II" {
		order = binary.LittleEndian
	}
	offset := uint64(order.Uint32(data[4:]))
	if offset+2 > uint64(len(data)) {
		return 0, errNoOrientation
	}
	count := int(order.Uint16(data[offset:]))
	entries := data[offset+2:]
	for i := 0; i < count && (i+1)*12 <= len(entries); i++ {
		if entry := entries[i*12:]; order.Uint16(entry) == 0x0112 {
			return order.Uint16(entry[8:]), nil
		}
	}
	return 0, errNoOrientation
}

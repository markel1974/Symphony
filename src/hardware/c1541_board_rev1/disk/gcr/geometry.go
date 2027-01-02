package gcr

import (
	"fmt"
	"log"
)

// Track layout as produced by the 1541 ROM format routine (DOS 2.6, $FB0C-$FC33):
// the inter-sector gap is (capacity - sectors*358) / sectors, sectors are written
// physically in order 0..n-1, and the remainder is left as tail gap before sector 0.
//
//Zone	Track	Sectors	Capacity	Inter-sector gap	Sector+gap	Tail gap
//3   	1-17	21  	7692 byte	8 byte          	362 byte	90 byte
//2   	18-24	19   	7140 byte	17 byte         	371 byte	91 byte
//1     25-30	18   	6666 byte	12 byte         	366 byte	78 byte
//0   	31-35	17  	6247 byte	9 byte          	363 byte	76 byte

const (
	zone3Sectors = 21
	zone2Sectors = 19
	zone1Sectors = 18
	zone0Sectors = 17

	rpm                = 300.0
	systemClockReal    = 1000000.0 //  985248.0 1_022_727.0
	systemClockFactor  = 1.0       //systemClockReal / 985248.0
	systemClock        = systemClockReal * systemClockFactor
	rotationTimeCycles = (60.0 / rpm) * systemClock

	realTrackSizeBytesZone3 = 7692 // tracks 1-17  (21 sectors)
	realTrackSizeBytesZone2 = 7140 // tracks 18-24 (19 sectors)
	realTrackSizeBytesZone1 = 6666 // tracks 25-30 (18 sectors)
	realTrackSizeBytesZone0 = 6247 // tracks 31-35 (17 sectors)

	cyclesPerByteZone3 = rotationTimeCycles / realTrackSizeBytesZone3
	cyclesPerByteZone2 = rotationTimeCycles / realTrackSizeBytesZone2
	cyclesPerByteZone1 = rotationTimeCycles / realTrackSizeBytesZone1
	cyclesPerByteZone0 = rotationTimeCycles / realTrackSizeBytesZone0

	standardMaxTrack = 35
	physicalMaxTrack = 42
)

// _tracks stores a list of TrackData pointers representing track metadata, including sectors, speed zones, and offsets.
var _tracks []*TrackData

// _totalSectors holds the sector count of a standard 35-track .d64 image (683 sectors = 174,848 bytes).
var _totalSectors uint

// init initializes the track data across all 42 physical tracks reachable by the 1541 stepper mechanism.
func init() {
	_totalSectors = 0
	currentOffset := uint16(0)
	for trackIdx := uint8(0); trackIdx <= physicalMaxTrack; trackIdx++ {
		sectors, cyclesPerByte, _ := getTrackInfo(trackIdx)
		track := NewTrackData(trackIdx, currentOffset, sectors, cyclesPerByte)
		currentOffset += uint16(track.sectors)
		_tracks = append(_tracks, track)
		if trackIdx <= standardMaxTrack {
			_totalSectors += uint(track.sectors)
		}
	}
}

func getTrackInfo(trackIdx uint8) (sectors uint8, cyclesPerByte int, size int) {
	if trackIdx >= 1 && trackIdx <= 17 {
		cpb := cyclesPerByteZone3
		return zone3Sectors, int(cpb), realTrackSizeBytesZone3
	} else if trackIdx >= 18 && trackIdx <= 24 {
		cpb := cyclesPerByteZone2
		return zone2Sectors, int(cpb), realTrackSizeBytesZone2
	} else if trackIdx >= 25 && trackIdx <= 30 {
		cpb := cyclesPerByteZone1
		return zone1Sectors, int(cpb), realTrackSizeBytesZone1
	} else if trackIdx >= 31 && trackIdx <= physicalMaxTrack {
		cpb := cyclesPerByteZone0
		return zone0Sectors, int(cpb), realTrackSizeBytesZone0
	}
	return 0, 0, 0
}

// getTrackSizeForDensity returns the 300-RPM physical byte capacity (200,000 µs / bytePeriod)
// for a track written at UE7 hardware density d (0..3 -> 32/30/28/26 µs per byte).
func getTrackSizeForDensity(d uint8) int {
	switch d & 0x03 {
	case 3:
		return realTrackSizeBytesZone3
	case 2:
		return realTrackSizeBytesZone2
	case 1:
		return realTrackSizeBytesZone1
	default:
		return realTrackSizeBytesZone0
	}
}

// getImageSize calculates the total size of the image in bytes based on the number of sectors and bytes per sector.
func getImageSize() uint {
	return _totalSectors * blockBytesLen
}

// getTrackStart returns the index of the first usable track on the disk.
func getHalfTrackStart() uint8 {
	return 2
}

// getTrackCount calculates and returns the total number of tracks in the disk as a uint8 value.
func getHalfTrackCount() uint8 {
	return uint8(len(_tracks) * 2)
}

// getTrackSectors returns the number of sectors for the specified track index. If the index is invalid, it returns 0.
func getTrackSectors(idx uint8) uint8 {
	if idx >= uint8(len(_tracks)) {
		return 0
	}
	return _tracks[idx].sectors
}

// getTrackOffset returns the offset of a track within the disk image based on the track index.
// If the index is out of range, it returns 0.
func getTrackOffset(idx uint8) uint16 {
	if idx >= uint8(len(_tracks)) {
		return 0
	}
	return _tracks[idx].offset
}

// getMicroSecPerByte returns the number of microseconds required to process a single byte for the given track index.
// If the provided index exceeds the available tracks, it returns 0.
func getMicroSecPerByte(idx uint8) int {
	if idx >= uint8(len(_tracks)) {
		return 0
	}
	return _tracks[idx].microSecPerByte
}

// interSectorGap returns the inter-sector gap (in GCR bytes) that the 1541 ROM
// format routine writes after each data block of a track with the given capacity.
//
// ROM $FBE0-$FC24: needed = sectors * $166 (358); gap = (capacity - needed) / sectors
// (integer division). The ROM aborts the format if the gap is below 4 (error $05).
func interSectorGap(sectors uint8, capacity int) int {
	if sectors == 0 {
		return 0
	}
	gap := (capacity - int(sectors)*romSectorBudget) / int(sectors)
	if gap < 0 {
		return 0
	}
	return gap
}

// createGap creates and returns a byte slice of specified size filled with a constant gap byte value.
func createGap(s int) []byte {
	gap := make([]byte, s)
	for i := range gap {
		gap[i] = gapByte
	}
	return gap
}

// rawSector extracts a specific sector from a disk image based on track offset, header length, and sector index.
// Returns a sector-sized buffer and an error if the extraction fails due to bounds or other inconsistencies.
func rawSector(disk []uint8, headerLen uint8, trackOffset uint16, sectorIdx uint8) ([blockBytesLen]uint8, error) {
	var buffer [blockBytesLen]uint8
	rOffset := (int(trackOffset) + int(sectorIdx)) << 8
	begin := rOffset + int(headerLen)
	end := begin + blockBytesLen
	if begin > len(disk) || end > len(disk) {
		log.Printf("invalid start/end: %d - %d", begin, end)
		return buffer, fmt.Errorf("sector index out of range")
	}
	copy(buffer[:], disk[begin:end])
	return buffer, nil
}

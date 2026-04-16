package main

import (
	"encoding/binary"
	"fmt"
	"os"
)

const PageSize = 4096

// encodePageHeader: 페이지 번호와 아이템 수를 4096바이트 페이지의 헤더에 Big-Endian으로 인코딩
// - pageNum: offset 0~3 (uint32)
// - itemCount: offset 4~5 (uint16)
// 반환: 4096바이트 페이지
func encodePageHeader(pageNum uint32, itemCount uint16) []byte {
	// TODO: 구현하세요
	// 힌트: make([]byte, PageSize)로 페이지를 만들고,
	//       binary.BigEndian.PutUint32 / PutUint16 사용

	bytes := make([]byte, PageSize)
	binary.BigEndian.PutUint32(bytes[0:4], pageNum)
	binary.BigEndian.PutUint16(bytes[4:6], itemCount)

	return bytes
}

// decodePageHeader: 4096바이트 페이지에서 헤더를 읽어 페이지 번호와 아이템 수를 반환
func decodePageHeader(page []byte) (pageNum uint32, itemCount uint16) {
	// TODO: 구현하세요
	// 힌트: binary.BigEndian.Uint32 / Uint16 사용

	pageNum = binary.BigEndian.Uint32(page[0:4])
	itemCount = binary.BigEndian.Uint16(page[4:6])

	return pageNum, itemCount
}

func main() {
	// 1. 인코딩
	page := encodePageHeader(42, 7)

	// 2. 파일에 쓰기
	err := os.WriteFile("test.db", page, 0644)
	if err != nil {
		fmt.Println("쓰기 실패:", err)
		return
	}

	// 3. 파일에서 읽기
	data, err := os.ReadFile("test.db")
	if err != nil {
		fmt.Println("읽기 실패:", err)
		return
	}

	// 4. 디코딩 & 검증
	num, count := decodePageHeader(data)
	fmt.Printf("페이지 번호: %d, 아이템 수: %d\n", num, count)
	fmt.Printf("페이지 크기: %d bytes\n", len(data))

	// 정리
	os.Remove("test.db")
}

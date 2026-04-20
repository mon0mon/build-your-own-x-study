package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
)

const PageSize = 4096

// ErrInvalidPageSize 센티널 에러: 호출자가 errors.Is로 에러 종류를 구분할 수 있다
var ErrInvalidPageSize = errors.New("invalid page size")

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

func loadPageFromFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		// ① 맥락 감싸기: 어떤 파일을 읽다가 실패했는지 + 원본 에러 보존
		return nil, fmt.Errorf("페이지 파일 읽기 실패(%s): %w", path, err)
	}

	if len(data) != PageSize {
		// ② 센티널 에러 감싸기: 호출자가 errors.Is(err, ErrInvalidPageSize)로 구분 가능
		return nil, fmt.Errorf("%w: got %d bytes, want %d", ErrInvalidPageSize, len(data), PageSize)
	}

	return data, nil
}

func main() {
	// === 정상 케이스 ===
	fmt.Println("=== 테스트 1: 정상 케이스 ===")
	page := encodePageHeader(42, 7)
	os.WriteFile("test.db", page, 0644)

	data, err := loadPageFromFile("test.db")
	if err != nil {
		fmt.Println("실패:", err)
	} else {
		num, count := decodePageHeader(data)
		fmt.Printf("페이지 번호: %d, 아이템 수: %d\n", num, count)
	}

	// === 파일 없음 케이스 ===
	fmt.Println("\n=== 테스트 2: 존재하지 않는 파일 ===")
	_, err = loadPageFromFile("없는파일.db")
	if errors.Is(err, os.ErrNotExist) {
		fmt.Println("→ 파일이 없음 — 새로 생성하면 됨")
	} else if err != nil {
		fmt.Println("→ 기타 에러:", err)
	}

	// === 크기 불일치 케이스 ===
	fmt.Println("\n=== 테스트 3: 크기가 잘못된 파일 ===")
	os.WriteFile("bad.db", []byte("짧은 데이터"), 0644)
	_, err = loadPageFromFile("bad.db")
	if errors.Is(err, ErrInvalidPageSize) {
		fmt.Println("→ 페이지 크기 불일치 — 파일이 손상됨")
	} else if err != nil {
		fmt.Println("→ 기타 에러:", err)
	}
	fmt.Println("  전체 에러 메시지:", err)

	// 정리
	os.Remove("test.db")
	os.Remove("bad.db")
}

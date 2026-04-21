package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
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

func loadPageV2(path string) ([]byte, error) {
	f, err := os.Open(path)

	if err != nil {
		return nil, fmt.Errorf("페이지 파일 열기 실패(%s): %w", path, err)
	}
	defer f.Close()

	buf := make([]byte, PageSize)
	n, err := io.ReadFull(f, buf)

	if err != nil {
		return nil, fmt.Errorf("페이지 읽기 실패(%s): %w", path, err)
	}

	if n != PageSize {
		return nil, ErrInvalidPageSize
	}

	return buf, nil
}

func savePage(path string, page []byte) (err error) {
	// 1. os.Create로 파일 생성
	f, err := os.Create(path)

	if err != nil {
		return fmt.Errorf("파일 생성 실패(%s): %w", path, err)
	}

	// 2. defer 익명 함수로 Close 에러 캡쳐
	defer func() {
		if cerr := f.Close(); cerr != nil {
			if err == nil {
				err = cerr
			} else {
				err = fmt.Errorf("%w (close: %v)", err, cerr)
			}
		}
	}()

	// 3. f.Write로 page 쓰기
	if _, err = f.Write(page); err != nil {
		return fmt.Errorf("페이지 쓰기 실패(%s): %w", path, err)
	}

	// 4. (선택) f.Sync()로 fsync
	if err = f.Sync(); err != nil {
		return fmt.Errorf("fsync 실패(%s): %w", path, err)
	}

	return nil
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

	// === 실패 케이스 ===
	fmt.Println("\n=== 테스트 4: 잘못된 파일 ===")
	_, err = loadPageV2("없는파일.db")
	fmt.Printf("%T\n", err)
	fmt.Printf("%#v\n", err)

	var pe *os.PathError
	if errors.As(err, &pe) {
		fmt.Println("작업:", pe.Op)
		fmt.Println("경로:", pe.Path)
		fmt.Println("원인:", pe.Err)
	}

	// 10KB 파일 만들기
	big := make([]byte, 10000)
	os.WriteFile("big.db", big, 0644)

	// loadPageV2로 읽어보기 -> 에러? 성공?
	fmt.Println("\n=== 테스트 5: 10KB 큰 파일 읽기 ===")
	data, err = loadPageV2("big.db")
	fmt.Printf("err: %v, len: %d\n", err, len(data))

	// fsync
	fmt.Println("\n=== 테스트 6: savePage 정상 케이스 ===")
	written := encodePageHeader(7, 3)
	if err := savePage("saved.db", written); err != nil {
		fmt.Println("실패:", err)
	} else {
		// 저장 후 다시 읽어서 왕복 검증
		loaded, _ := loadPageV2("saved.db")
		num, count := decodePageHeader(loaded)
		fmt.Printf("저장->읽기 왕복: pageNum=%d, itemCount=%d\n", num, count)
	}

	// 정리
	os.Remove("test.db")
	os.Remove("bad.db")
	os.Remove("big.db")
	os.Remove("saved.db")
}

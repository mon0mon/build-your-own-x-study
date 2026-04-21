# Build Your Own Database From Scratch (in Go)

관계형 데이터베이스를 **표준 라이브러리만으로** 밑바닥부터 구현하는 학습 프로젝트.

> 상위 모노레포: [build-your-own-x](../../README.md)

---

## 무엇을 만드는가

디스크 기반의 영속 저장소 위에 올라가는 작은 관계형 DB를 단계적으로 조립합니다.
한 번에 전체를 만들지 않고, 한 챕터씩 **"이전 챕터에서 만든 것을 이번 챕터가 쓸 수 있도록"** 쌓아 올립니다.

최종 목표물의 개념 구조:

```
SQL 유사 쿼리 레이어
        │
   트랜잭션 / WAL
        │
     B+Tree 인덱스
        │
   페이지 매니저 (freelist, pager)
        │
   페이지 입출력 (4KB, fsync)
        │
       파일 시스템
```

## 왜 Go로 만드는가

- **표준 라이브러리의 완결성** — `encoding/binary`, `os`, `io`, `syscall`만으로 파일 포맷부터 fsync까지 다룰 수 있음.
- **명시적 에러 흐름** — DB 구현에서는 "어느 단계에서 어떤 에러가 났는지"가 매우 중요한데 Go의 `errors.Is`/`errors.As`/`%w` 래핑이 이 학습에 적합.
- **defer로 리소스 정리** — 파일 디스크립터, 락 해제, 트랜잭션 abort 등 DB 코드에 자연스럽게 맞음.
- **동시성 모델** — 나중에 동시 트랜잭션을 다룰 때 goroutine/channel 기반으로 실험하기 용이.

## 커리큘럼 진행도

챕터 번호는 `<Chapter>.<Section>.<Step>` 체계로, 커밋 메시지와 1:1 대응됩니다.

### Chapter 0 — 사전 준비 (진행 중)

| 단계 | 주제 | 상태 | 핵심 개념 |
|------|------|------|----------|
| 0.1.1 | 페이지 헤더 인코딩/디코딩 | ✅ | Big-Endian 바이트 배치, 4KB 페이지 구조 |
| 0.1.2 | 에러 처리 패턴 | ✅ | 센티널 에러, `%w` 래핑, `errors.Is`/`errors.As` |
| 0.1.3 | `defer`와 리소스 정리 | ✅ | Named return으로 Close 에러 캡쳐, fsync |
| 0.2.x | (예정) 파일 I/O 추상화 | ⏳ | `io.ReaderAt`/`io.WriterAt`, 부분 읽기/쓰기 |

### 이후 챕터 (계획)

- **Chapter 1** — 페이지 매니저: freelist, 페이지 할당/해제, 단일 파일에 다수 페이지 관리
- **Chapter 2** — B+Tree: 삽입/검색/삭제, 노드 분할/병합
- **Chapter 3** — Write-Ahead Log: redo 로깅, crash recovery
- **Chapter 4** — 트랜잭션: ACID 보장, 격리 수준
- **Chapter 5** — 쿼리 인터페이스

> 계획은 학습 진행에 따라 조정됩니다. 실제로 커밋된 범위가 곧 현재 상태입니다.

## 현재 코드 훑어보기

`page.go`에 챕터 0의 산출물이 모여 있습니다.

| 함수 | 역할 |
|------|------|
| `encodePageHeader(pageNum, itemCount)` | 4KB 페이지의 선두 6바이트에 헤더를 Big-Endian으로 기록 |
| `decodePageHeader(page)` | 페이지에서 헤더를 역직렬화 |
| `loadPageFromFile(path)` | `os.ReadFile` 기반 전체 읽기 + 크기 검증 |
| `loadPageV2(path)` | `os.Open` + `io.ReadFull` 기반의 더 정교한 읽기 |
| `savePage(path, page)` | 쓰기 + `fsync` + `defer`로 Close 에러까지 반환 |
| `ErrInvalidPageSize` | 센티널 에러 (호출자가 `errors.Is`로 분기 가능) |

## 실행

```bash
cd Database/BuildYourOwnDtabaseFromScratchInGo
go run .
```

`main()`은 각 함수를 시나리오별로 호출하며 정상/실패 케이스를 출력합니다.

## 개발 원칙

1. **표준 라이브러리만 사용** — 외부 패키지 금지. go.mod의 dependency 블록이 비어 있는 것이 목표.
2. **한 커밋 = 한 개념** — 리팩터링과 기능 추가를 섞지 않음.
3. **테스트는 `main()`에서 시나리오로** — 초기에는 `go test` 대신 직접 실행으로 관찰. 추후 챕터에서 `testing` 패키지로 이관 예정.
4. **한국어 주석, 영어 식별자** — 개념 설명은 한국어로 남기되 심볼 이름은 Go 관용을 따름.

## 참고 자료

- [Build Your Own Database From Scratch](https://build-your-own.org/database/) — James Smith의 원 커리큘럼
- [Designing Data-Intensive Applications](https://dataintensive.net/) — 챕터 3 (Storage and Retrieval) 참고
- Go 표준 라이브러리 문서: [`encoding/binary`](https://pkg.go.dev/encoding/binary), [`os`](https://pkg.go.dev/os), [`io`](https://pkg.go.dev/io)

## 학습 로그

커밋 히스토리가 곧 학습 일지입니다.

```bash
git log --oneline -- Database/BuildYourOwnDtabaseFromScratchInGo
```

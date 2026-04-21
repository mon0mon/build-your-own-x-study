# Build Your Own X

> "What I cannot create, I do not understand." — Richard Feynman

직접 만들어보면서 배우는 학습 프로젝트 모노레포입니다.
각 디렉터리는 데이터베이스, 컴파일러, 운영체제 등 컴퓨터 공학의 핵심 구성요소를
"밑바닥부터" 구현해보는 독립적인 학습 트랙입니다.

---

## 목적

- **블랙박스를 풀어보기** — 평소 라이브러리/프레임워크로 추상화된 시스템을 직접 조립해 내부 동작을 체화합니다.
- **언어별 숙련도** — 각 트랙마다 구현 언어를 의도적으로 고정해 언어의 관용(idiom)까지 함께 익힙니다.
- **작은 스텝 커밋** — 한 커밋이 하나의 개념(예: "페이지 헤더 인코딩", "에러 처리 패턴")에 대응하도록 잘게 쪼개 학습 궤적이 그대로 git 히스토리로 남도록 합니다.

## 학습 방식

1. **공식 자료를 기준으로** — 각 트랙은 특정 책/강의/튜토리얼을 뼈대로 삼습니다. 세부 구현은 내 것이지만 커리큘럼은 원저자를 따릅니다.
2. **단계별 스펙 → 구현 → 회고** — 하나의 단계는 "이 단계에서 만들 것이 무엇인가"를 먼저 기술하고, 구현한 뒤, 배운 점을 커밋 메시지/옵시디언 노트에 남깁니다.
3. **커밋 컨벤션** — `study(<track-id>): <topic> — <step>.<substep> <title>` 형식으로 어느 트랙의 몇 번째 단계인지 한눈에 보이게 작성합니다.
   - 예시: `study(buildyourownx): database — 0.1.2 에러 처리 패턴`

## 트랙

| 트랙 | 언어 | 상태 | 설명 |
|------|------|------|------|
| [Database/BuildYourOwnDtabaseFromScratchInGo](Database/BuildYourOwnDtabaseFromScratchInGo) | Go | 진행 중 (Chapter 0: 사전 준비) | 페이지 기반 스토리지 엔진부터 B+Tree, WAL, 트랜잭션까지 관계형 DB 내부를 직접 구현 |

> 트랙은 계속 추가될 예정입니다. 각 트랙 디렉터리의 README에 해당 학습의 커리큘럼, 사용 기술, 진행 현황이 정리되어 있습니다.

## 저장소 구조

```
build-your-own-x/
├── README.md                 ← (지금 보고 있는 파일) 모노레포 전체 안내
├── Database/                 ← 카테고리 디렉터리 (앞으로 Algorithm/, Compiler/, OS/ 등 추가 예정)
│   └── BuildYourOwnDtabaseFromScratchInGo/
│       ├── README.md         ← 트랙별 상세 안내
│       ├── go.mod
│       └── *.go
└── .gitignore
```

- **카테고리 디렉터리**(`Database/`, `Algorithm/` 등)는 비슷한 주제의 트랙들을 묶는 역할을 합니다.
- **트랙 디렉터리**가 실제 코드가 들어가는 단위이며, 각 트랙은 자체 빌드 도구(go.mod, package.json 등)를 가집니다.

## 사용 기술

트랙마다 의도적으로 다른 언어/런타임을 선택합니다.
모든 트랙은 외부 라이브러리 사용을 최소화하고 표준 라이브러리 위주로 구현합니다.

## 참고 자료

- [build-your-own-x](https://github.com/codecrafters-io/build-your-own-x) — 이 레포의 영감이 된 큐레이션 모음집
- 각 트랙의 참고 자료는 해당 트랙 README 하단에 정리되어 있습니다.

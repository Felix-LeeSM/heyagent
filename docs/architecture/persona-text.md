---
type: Architecture
title: letterway 자연어 값 설계
description: 정적 캐릭터 YAML의 다국어 산문을 검증하는 NaturalText 타입과 런타임 일반 문자열 경계.
tags: [letterway, persona, domain]
status: draft
---

# letterway 자연어 값 설계

## 정적 캐릭터 설정의 자연어 값 <a id="natural-text"></a>

한 파일 안에 한국어 배경 설정과 일본어·영어 실제 대사가 함께 들어가는 **[정적 캐릭터 설정(`personas/*.yaml`)](../plans/persona-template.md#natural-text)에 한해** 사람이 읽는 산문 필드를 `NaturalText` 구조체로 감싼다. 런타임 데이터베이스(`letters`, `relationship_memory`, `letter_notes`), HTTP API, LLM 구조화 JSON 입출력은 스키마 복잡도와 파싱 실패를 줄이기 위해 일반 UTF-8 `string`(필요 시 엔티티 단위 언어 칼럼)을 사용한다.

```go
package persona

type LanguageTag string

type NaturalText struct {
	Lang LanguageTag `yaml:"lang" json:"lang"`
	Text string      `yaml:"text" json:"text"`
}

type Contradiction struct {
	UsualBehavior       NaturalText `yaml:"usual_behavior"`
	ExceptionAndTrigger NaturalText `yaml:"exception_and_trigger"`
}

type TrustedFact struct {
	Key          string      `yaml:"key"`
	MinToneStage int         `yaml:"min_tone_stage"`
	Detail       NaturalText `yaml:"detail"`
}

type SampleLetters struct {
	OrdinaryDay            NaturalText `yaml:"ordinary_day"`
	AfterALongSilence      NaturalText `yaml:"after_a_long_silence"`
	DisagreementOrBoundary NaturalText `yaml:"disagreement_or_boundary"`
}

type DailyAnchors struct {
	MealNote    NaturalText `yaml:"meal_note"`
	CommuteNote NaturalText `yaml:"commute_note"`
	SmallDetail NaturalText `yaml:"small_detail"`
}

type InitialWorldState struct {
	CurrentStatus  NaturalText  `yaml:"current_status"`
	ActiveGoalNote NaturalText  `yaml:"active_goal_note"`
	DailyAnchors   DailyAnchors `yaml:"daily_anchors"`
}
```

- `lang`에는 해당 문구를 작성한 언어의 BCP 47 태그(`ko`, `ja`, `en`)를 적는다. 예: 한국어로 쓴 캐릭터 배경 메모는 `{lang: ko, text: "퇴근길에 사진을 찍는다."}`, 일본어 대표 예시 편지는 `{lang: ja, text: "帰りに一枚だけ撮ったよ。"}`로 둔다.
- 캐릭터 ID, `primary_language`(`ja`·`en`), `density_seed`, `schedule_profile`, `photo_cadence`, 도시 시간대(`IANA`), 생년월일, `min_tone_stage`(`2` 또는 `3`), 성향 태그, 사진 ID는 일반 산문과 섞지 않고 각자의 식별자·날짜·정수·열거 타입으로 검증한다.
- YAML 로더는 기동·테스트 시점에 필수 값 누락, `NaturalText` 자리에 들어온 평문 문자열, 비어 있거나 잘못된 `lang` 태그, 공백뿐인 `text`를 즉시 거부한다. 작가 전용 메모(`author_notes`)는 로더 단계에서 폐기해 런타임 메모리에 올리지 않는다.
- [10K 컨텍스트 조립](../plans/letterway/persona-and-memory.md#context-and-prompt) 시에는 현재 관계의 `tone_stage`에 따라 `base` 설정과 해금된 `trusted` 항목, `boundaries`, 예시 편지 3통 전문에서 본문(`Text`)만 꺼내 프롬프트를 구성하며, 시트 원문 전체의 무분별한 로그 출력은 금지한다.

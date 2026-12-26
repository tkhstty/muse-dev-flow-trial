package skillcheck

import (
	"regexp"
	"strings"
)

// Requirement is a required phrase or pattern in the skill document.
type Requirement struct {
	Name    string
	Phrase  string
	Pattern *regexp.Regexp
}

var acceptanceIDPattern = regexp.MustCompile(`AC-[0-9]+`)

// Requirements returns the checks applied to the issue-creation skill.
func Requirements() []Requirement {
	return []Requirement{
		{Name: "frontmatter name", Phrase: "name: issue-creation"},
		{Name: "frontmatter description", Phrase: "description:"},
		{Name: "使う場面", Phrase: "## 使う場面"},
		{Name: "使わない場面", Phrase: "## 使わない場面"},
		{Name: "確認する質問", Phrase: "## 確認する質問"},
		{Name: "目的の確認", Phrase: "目的"},
		{Name: "受け入れ条件の確認", Phrase: "受け入れ条件"},
		{Name: "対象外の確認", Phrase: "対象外"},
		{Name: "検証方法の確認", Phrase: "検証方法"},
		{Name: "出力形式", Phrase: "## 出力形式"},
		{Name: "副作用ルール", Phrase: "## 副作用ルール"},
		{Name: "規模判定", Phrase: "## 規模判定"},
		{Name: "サブIssue分解要否", Phrase: "サブIssue分解"},
		{Name: "受け入れ基準ID", Phrase: "受け入れ基準ID"},
		{Name: "受け入れ基準IDの例", Pattern: acceptanceIDPattern},
		{Name: "E2E要否", Phrase: "E2E要否"},
		{Name: "方針確認論点", Phrase: "方針確認"},
		{Name: "外部書き込みゲート", Phrase: "外部書き込み"},
		{Name: "破壊的操作ゲート", Phrase: "破壊的操作"},
		{Name: "許可前は起票しない", Phrase: "許可前は起票しない"},
		{Name: "起票先の提示", Phrase: "起票先"},
		{Name: "タイトルの提示", Phrase: "タイトル"},
		{Name: "本文の最終案の提示", Phrase: "本文の最終案"},
		{Name: "明示的な許可", Phrase: "明示的な許可"},
		{Name: "重複Issue確認", Phrase: "重複Issue"},
		{Name: "起票後のIssue番号", Phrase: "Issue番号"},
		{Name: "起票後のURL", Phrase: "URL"},
		{Name: "起票後確認", Phrase: "作成されたことを確認"},
		{Name: "変更時の再許可", Phrase: "改めて許可"},
	}
}

// Validate returns the names of requirements missing from content.
// An empty result means the document satisfies every requirement.
func Validate(content string) []string {
	var missing []string
	for _, requirement := range Requirements() {
		if requirement.Pattern != nil {
			if !requirement.Pattern.MatchString(content) {
				missing = append(missing, requirement.Name)
			}
			continue
		}
		if !strings.Contains(content, requirement.Phrase) {
			missing = append(missing, requirement.Name)
		}
	}
	return missing
}

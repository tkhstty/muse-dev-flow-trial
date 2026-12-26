package skillcheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateAcceptsCompleteSkill(t *testing.T) {
	content := strings.Join([]string{
		"name: issue-creation",
		"description: test",
		"## 使う場面",
		"## 使わない場面",
		"## 確認する質問",
		"目的",
		"受け入れ条件",
		"対象外",
		"検証方法",
		"## 出力形式",
		"## 副作用ルール",
		"## 規模判定",
		"サブIssue分解",
		"受け入れ基準ID",
		"AC-1",
		"E2E要否",
		"方針確認",
		"外部書き込み",
		"破壊的操作",
		"許可前は起票しない",
		"起票先",
		"タイトル",
		"本文の最終案",
		"明示的な許可",
		"重複Issue",
		"Issue番号",
		"URL",
		"作成されたことを確認",
		"改めて許可",
	}, "\n")

	if missing := Validate(content); len(missing) != 0 {
		t.Fatalf("Validate() missing = %v, want none", missing)
	}
}

func TestValidateReportsMissingRequirements(t *testing.T) {
	content := "## 使う場面\n目的\n受け入れ条件\n"

	missing := Validate(content)
	if len(missing) == 0 {
		t.Fatal("Validate() missing is empty, want missing requirements")
	}

	for _, want := range []string{
		"使わない場面",
		"規模判定",
		"E2E要否",
		"方針確認論点",
		"外部書き込みゲート",
		"許可前は起票しない",
		"起票後確認",
		"受け入れ基準IDの例",
	} {
		if !contains(missing, want) {
			t.Errorf("Validate() missing = %v, want it to contain %q", missing, want)
		}
	}
}

func TestValidateRejectsEmptyDocument(t *testing.T) {
	missing := Validate("")
	if len(missing) != len(Requirements()) {
		t.Fatalf("Validate(\"\") reported %d missing requirements, want %d", len(missing), len(Requirements()))
	}
}

func TestRepositorySkillSatisfiesRequirements(t *testing.T) {
	path := filepath.Join("..", "..", "skills", "issue-creation", "SKILL.md")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read skill: %v", err)
	}

	if missing := Validate(string(content)); len(missing) != 0 {
		t.Fatalf("repository skill is missing requirements: %v", missing)
	}
}

func TestRequiredFilesExist(t *testing.T) {
	for _, path := range []string{
		filepath.Join("..", "..", "README.md"),
		filepath.Join("..", "..", "AGENTS.md"),
		filepath.Join("..", "..", "SPEC.md"),
		filepath.Join("..", "..", "LICENSE"),
		filepath.Join("..", "..", ".github", "pull_request_template.md"),
		filepath.Join("..", "..", "skills", "issue-creation", "examples", "input.md"),
		filepath.Join("..", "..", "skills", "issue-creation", "examples", "output.md"),
	} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("required file %s: %v", path, err)
		}
	}
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

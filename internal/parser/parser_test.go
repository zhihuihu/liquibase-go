package parser

import (
	"testing"
)

func TestParseChangeLog(t *testing.T) {
	content := `--liquibase formatted sql

--changeset ygc:20250923001-1
--preconditions onFail:MARK_RAN onError:MARK_RAN
--precondition-sql-check expectedResult:0 SELECT count(1) FROM information_schema.tables WHERE table_schema = 'public' AND table_name = 'toolkit_report_folder'
--comment 初始化表 toolkit_report_folder
CREATE TABLE toolkit_report_folder (
    id int8 NOT NULL,
    creator varchar(128) NULL,
    create_time timestamp DEFAULT CURRENT_TIMESTAMP NULL,
    CONSTRAINT toolkit_report_folder_pkey PRIMARY KEY (id)
);
CREATE INDEX trf_idx_name ON toolkit_report_folder USING btree (name);
`

	changelog, err := ParseChangeLog(content)
	if err != nil {
		t.Fatalf("ParseChangeLog failed: %v", err)
	}

	if len(changelog.Changesets) != 1 {
		t.Errorf("Expected 1 changeset, got %d", len(changelog.Changesets))
	}

	changeset := changelog.Changesets[0]

	if changeset.Author != "ygc" {
		t.Errorf("Expected author 'ygc', got '%s'", changeset.Author)
	}

	if changeset.ID != "20250923001-1" {
		t.Errorf("Expected ID '20250923001-1', got '%s'", changeset.ID)
	}

	if changeset.Comment != "初始化表 toolkit_report_folder" {
		t.Errorf("Expected comment '初始化表 toolkit_report_folder', got '%s'", changeset.Comment)
	}

	if changeset.Precondition == nil {
		t.Error("Expected precondition, got nil")
	}

	if changeset.Precondition.OnFail != "MARK_RAN" {
		t.Errorf("Expected onFail 'MARK_RAN', got '%s'", changeset.Precondition.OnFail)
	}

	if changeset.Precondition.OnError != "MARK_RAN" {
		t.Errorf("Expected onError 'MARK_RAN', got '%s'", changeset.Precondition.OnError)
	}

	if changeset.Precondition.SQLCheck == nil {
		t.Error("Expected SQLCheck, got nil")
	}

	if changeset.Precondition.SQLCheck.ExpectedResult != "0" {
		t.Errorf("Expected expectedResult '0', got '%s'", changeset.Precondition.SQLCheck.ExpectedResult)
	}

	if !contains(changeset.SQL, "CREATE TABLE toolkit_report_folder") {
		t.Error("Expected SQL to contain 'CREATE TABLE toolkit_report_folder'")
	}

	if !contains(changeset.SQL, "CREATE INDEX trf_idx_name") {
		t.Error("Expected SQL to contain 'CREATE INDEX trf_idx_name'")
	}
}

func TestParseMultipleChangesets(t *testing.T) {
	content := `--liquibase formatted sql

--changeset user1:001
--comment First changeset
CREATE TABLE table1 (id INT);

--changeset user2:002
--comment Second changeset
CREATE TABLE table2 (id INT);
`

	changelog, err := ParseChangeLog(content)
	if err != nil {
		t.Fatalf("ParseChangeLog failed: %v", err)
	}

	if len(changelog.Changesets) != 2 {
		t.Errorf("Expected 2 changesets, got %d", len(changelog.Changesets))
	}

	if changelog.Changesets[0].Author != "user1" {
		t.Errorf("Expected first author 'user1', got '%s'", changelog.Changesets[0].Author)
	}

	if changelog.Changesets[1].Author != "user2" {
		t.Errorf("Expected second author 'user2', got '%s'", changelog.Changesets[1].Author)
	}
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

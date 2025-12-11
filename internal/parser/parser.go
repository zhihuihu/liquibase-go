package parser

import (
	"bufio"
	"fmt"
	"regexp"
	"strings"
)

// Precondition represents a precondition for a changeset
type Precondition struct {
	OnFail   string
	OnError  string
	SQLCheck *SQLCheck
}

// SQLCheck represents a SQL check precondition
type SQLCheck struct {
	ExpectedResult string
	SQL            string
}

// Changeset represents a single changeset in a Liquibase file
type Changeset struct {
	ID           string
	Author       string
	Precondition *Precondition
	Comment      string
	SQL          string
}

// ChangeLog represents a complete changelog file
type ChangeLog struct {
	Changesets []*Changeset
}

// ParseChangeLog parses a Liquibase formatted SQL file
func ParseChangeLog(content string) (*ChangeLog, error) {
	changelog := &ChangeLog{
		Changesets: make([]*Changeset, 0),
	}

	scanner := bufio.NewScanner(strings.NewReader(content))
	var currentChangeset *Changeset
	var sqlBuffer strings.Builder

	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)

		// Skip empty lines and format declaration
		if trimmed == "" || strings.HasPrefix(trimmed, "--liquibase formatted sql") {
			continue
		}

		// Parse changeset header
		if strings.HasPrefix(trimmed, "--changeset") {
			// Save previous changeset if exists
			if currentChangeset != nil {
				currentChangeset.SQL = strings.TrimSpace(sqlBuffer.String())
				changelog.Changesets = append(changelog.Changesets, currentChangeset)
				sqlBuffer.Reset()
			}

			currentChangeset = parseChangesetHeader(trimmed)
			continue
		}

		// Parse preconditions
		if strings.HasPrefix(trimmed, "--preconditions") {
			if currentChangeset != nil {
				currentChangeset.Precondition = parsePreconditions(trimmed)
			}
			continue
		}

		// Parse precondition-sql-check
		if strings.HasPrefix(trimmed, "--precondition-sql-check") {
			if currentChangeset != nil && currentChangeset.Precondition != nil {
				currentChangeset.Precondition.SQLCheck = parseSQLCheck(trimmed)
			}
			continue
		}

		// Parse comment
		if strings.HasPrefix(trimmed, "--comment") {
			if currentChangeset != nil {
				currentChangeset.Comment = parseComment(trimmed)
			}
			continue
		}

		// Collect SQL statements
		if currentChangeset != nil && !strings.HasPrefix(trimmed, "--") {
			if trimmed != "" {
				if sqlBuffer.Len() > 0 {
					sqlBuffer.WriteString("\n")
				}
				sqlBuffer.WriteString(line)
			}
		}
	}

	// Save last changeset
	if currentChangeset != nil {
		currentChangeset.SQL = strings.TrimSpace(sqlBuffer.String())
		changelog.Changesets = append(changelog.Changesets, currentChangeset)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error parsing changelog: %w", err)
	}

	return changelog, nil
}

// parseChangesetHeader parses the changeset header line
// Format: --changeset author:id
func parseChangesetHeader(line string) *Changeset {
	// Remove the "--changeset " prefix
	content := strings.TrimPrefix(line, "--changeset")
	content = strings.TrimSpace(content)

	parts := strings.Split(content, ":")
	changeset := &Changeset{}

	if len(parts) >= 2 {
		changeset.Author = strings.TrimSpace(parts[0])
		changeset.ID = strings.TrimSpace(parts[1])
	}

	return changeset
}

// parsePreconditions parses the preconditions line
// Format: --preconditions onFail:MARK_RAN onError:MARK_RAN
func parsePreconditions(line string) *Precondition {
	precond := &Precondition{}

	// Extract key=value pairs
	re := regexp.MustCompile(`(\w+):(\w+)`)
	matches := re.FindAllStringSubmatch(line, -1)

	for _, match := range matches {
		key := match[1]
		value := match[2]

		switch key {
		case "onFail":
			precond.OnFail = value
		case "onError":
			precond.OnError = value
		}
	}

	return precond
}

// parseSQLCheck parses the SQL check precondition
// Format: --precondition-sql-check expectedResult:0 SELECT ...
func parseSQLCheck(line string) *SQLCheck {
	sqlCheck := &SQLCheck{}

	// Extract expectedResult value
	re := regexp.MustCompile(`expectedResult:(\d+)`)
	matches := re.FindStringSubmatch(line)
	if len(matches) > 1 {
		sqlCheck.ExpectedResult = matches[1]
	}

	// Extract SQL part (everything after SELECT)
	selectIdx := strings.Index(line, "SELECT")
	if selectIdx != -1 {
		sqlCheck.SQL = strings.TrimSpace(line[selectIdx:])
	}

	return sqlCheck
}

// parseComment parses the comment line
// Format: --comment 初始化表 toolkit_report_folder
func parseComment(line string) string {
	return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "--comment"))
}

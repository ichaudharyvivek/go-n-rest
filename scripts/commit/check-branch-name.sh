#!/bin/bash

# Get current branch name
branch=$(git branch --show-current)

# Define allowed branch patterns
allowed_patterns=(
	"^main$"
	"^feature/.*" "^fix/.*"
	"^refactor/.*" "^perf/.*"
	"^test/.*" "^docs/.*" "^style/.*"
	"^chore/.*" "^ci/.*"
)

# Check if branch matches any allowed pattern
for pattern in "${allowed_patterns[@]}"; do
	if [[ $branch =~ $pattern ]]; then
		echo "Branch name is valid: $branch"
		exit 0
	fi
done

echo "Invalid branch name: $branch"
echo "Use: feature/*, fix/*, chore/*, etc."
exit 1

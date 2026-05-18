#!/bin/bash
# Block direct go build/go test invocations; enforce `task` usage.
INPUT=$(cat)
COMMAND=$(echo "$INPUT" | python3 -c "import json,sys; d=json.load(sys.stdin); print(d.get('tool_input',{}).get('command',''))" 2>/dev/null)

if echo "$COMMAND" | grep -qE '(^|\s)go build(\s|$)'; then
  echo "Use \`task build\` instead of \`go build\`." >&2
  exit 2
fi

if echo "$COMMAND" | grep -qE '(^|\s)go test\s+-run\s'; then
  echo "Use \`task test:single\` instead of \`go test -run TestNamePattern ./...\`." >&2
  exit 2
fi

if echo "$COMMAND" | grep -qE '(^|\s)go test(\s|$)'; then
  echo "Use \`task test\` instead of \`go test\`." >&2
  exit 2
fi

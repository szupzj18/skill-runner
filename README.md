# Skill Runner

A lightweight skill execution framework.

## Overview

Skill Runner provides a simple and extensible way to discover, load, and execute skills.

## Installation

```bash
go get github.com/openclaw/skill-runner
```

## Usage

```go
package main

import (
    "github.com/openclaw/skill-runner/pkg/runner"
)

func main() {
    r := runner.New()
    // Load and run skills
}
```

## License

MIT

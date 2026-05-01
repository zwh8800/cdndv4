# AGENTS.md

D&D 5e TUI game with headless rule engine. Two Go modules in one repo.

## Quick Reference

```bash
# Build everything
go build ./...

# Run all tests (game module)
go test ./game/... -count=1

# Run all tests (dnd-core module)
go test ./dnd-core/... -count=1

# Run single test
go test ./game/internal/screens/combat -run TestCombatInit -v

# Vet check
go vet ./game/... ./dnd-core/...

# Run the game
go run ./game/cmd/cdnd/
```

## Architecture

### Module Layout
```
cdndv4/
├── go.mod                    # Module: github.com/zwh8800/cdndv4
├── dnd-core/                 # Headless D&D 5e engine (178+ APIs)
│   ├── pkg/engine/           # Public API entry point
│   ├── pkg/model/            # Data structures
│   ├── pkg/rules/            # Pure rule calculations
│   ├── pkg/data/             # SRD content (spells, feats, monsters)
│   ├── pkg/dice/             # Dice parser
│   └── pkg/storage/          # Storage abstraction
└── game/                     # TUI layer (Bubble Tea v2)
    ├── cmd/cdnd/main.go      # Entry point
    └── internal/
        ├── app/              # Root tea.Model, screen routing
        ├── state/            # ScreenState enum, Screen interface
        ├── theme/            # Colors, styles, Unicode icons
        ├── engine/           # Adapter wrapping dnd-core
        ├── save/             # Multi-slot save system
        ├── ai/               # AI DM interface (stub)
        ├── components/       # Reusable UI widgets
        └── screens/          # Game screens (9 total)
```

### Key Interfaces

**Screen interface** (game/internal/state/state.go):
```go
type Screen interface {
    Init() tea.Cmd
    Update(msg tea.Msg) (Screen, tea.Cmd)
    View() string
}
```

**ScreenState enum**: Title, LoadGame, CharCreate, Exploration, Combat, Inventory, QuestLog, Rest, Dialog

**Engine adapter** (game/internal/engine/adapter.go): Wraps dnd-core's 178+ APIs with simplified signatures. All screens use this, never import dnd-core directly.

## Critical Patterns

### Bubble Tea v2 API (NOT v1)
- Import: `charm.land/bubbletea/v2` (NOT `github.com/charmbracelet/bubbletea`)
- `View()` returns `tea.View` (NOT `string`)
- Create view: `tea.NewView(content string)`
- Alt screen: `view.AltScreen = true` in View()
- Key type: `tea.KeyPressMsg` (NOT `tea.KeyMsg`)
- Key string: `msg.String()` returns "q", "enter", "up", "ctrl+c", etc.
- Space bar: `"space"` (NOT `" "`)

### Lip Gloss v2
- Import: `charm.land/lipgloss/v2` (NOT `github.com/charmbracelet/lipgloss`)
- `lipgloss.Color()` returns `color.Color` interface (NOT a string type)
- Colors must be `var`, not `const` (interface values can't be const)

### dnd-core Conventions
- All engine methods: `func (e *Engine) Method(ctx context.Context, req Request) (*Result, error)`
- Model IDs: `model.ID` (string type)
- Ability scores: `model.AbilityScores` (NOT `model.Abilities`)
- Chinese names in data: races="人类", classes="战士", etc.
- Tests use `testify` assertions

### Save System
- Location: `~/.cdndv4/saves/`
- Format: `slot_N.json` (metadata + data)
- Auto-save slot: 0

## Testing

- **26 test files** across both modules
- Tests co-located with source (`*_test.go`)
- Use `testify` for assertions: `assert.Equal(t, expected, actual)`
- Run with `-count=1` to disable cache
- No integration test service requirements

## Common Pitfalls

1. **Wrong Bubble Tea import**: Must be `charm.land/bubbletea/v2`, not github.com path
2. **lipgloss.Color as const**: Use `var` since it returns interface
3. **Grid generic syntax**: `mapview.Grid[Tile]` not `mapview.Grid`
4. **GenerateDungeon params**: Takes 3 args (width, height, rooms)
5. **Ability modifier**: Floor division, not truncation `(score-10)/2` gives -4 for score=1, need -5
6. **Chinese data values**: Race/class names in dnd-core are Chinese strings

## UI Language Rule (UI语言规则)

**All user-visible UI text MUST be in Chinese (简体中文).**

This includes:
- Menu labels, button text, prompts
- Status messages, error messages
- Help text, tooltips
- Quest descriptions, dialog text
- Item names, skill names, ability names
- Mock/test data in screens

### Exceptions (保持英文):
- Brand name: "D&D 5e" (not translated)
- ASCII art banners
- Key binding labels in brackets: [Enter], [Esc], [B], [Y], [N], etc.
- Format specifiers: %s, %d, %+d, %.1f
- Code identifiers (variable names, function names)

### Standard D&D 5e Translations:
| English | Chinese |
|---------|---------|
| STR/DEX/CON/INT/WIS/CHA | 力量/敏捷/体质/智力/感知/魅力 |
| AC (Armor Class) | 护甲等级 |
| HP (Hit Points) | 生命值 |
| Hit Dice | 生命骰 |
| Spell Slots | 法术位 |
| Short Rest / Long Rest | 短休 / 长休 |
| Initiative | 先攻 |
| Weapon / Armor / Consumable | 武器 / 护甲 / 消耗品 |
| Common / Uncommon / Rare | 普通 / 稀有 / 罕见 |

### Skill Names (技能名称):
| English | Chinese |
|---------|---------|
| Acrobatics | 特技 |
| Animal Handling | 驯兽 |
| Arcana | 奥秘 |
| Athletics | 运动 |
| Deception | 欺骗 |
| History | 历史 |
| Insight | 洞察 |
| Intimidation | 威吓 |
| Investigation | 调查 |
| Medicine | 医药 |
| Nature | 自然 |
| Perception | 察觉 |
| Performance | 表演 |
| Persuasion | 说服 |
| Religion | 宗教 |
| Sleight of Hand | 巧手 |
| Stealth | 隐匿 |
| Survival | 求生 |

## File Counts

| Area | Files | Purpose |
|------|-------|---------|
| dnd-core/pkg/engine | 70 | Engine API |
| dnd-core/pkg/model | 42 | Data structures |
| dnd-core/pkg/data | 17 | SRD content |
| game/internal/screens | 21 | Game screens |
| game/internal/components | 14 | UI widgets |
| game/internal (other) | 15 | State/theme/engine/save/ai |

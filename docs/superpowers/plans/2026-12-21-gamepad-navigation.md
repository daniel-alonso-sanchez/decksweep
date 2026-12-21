# Gamepad & Keyboard Navigation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Enable keyboard and Steam Deck gamepad list navigation (Up/Down arrow keys for navigation, Enter/Space for toggling item selection via Button A) with automatic scrolling and visual highlight.

**Architecture:** Extend `GameTable` with focused index state and navigation methods (`FocusNext`, `FocusPrevious`, `ToggleFocusedSelection`, `ResetFocus`). Connect `w.Canvas().SetOnTypedKey` in `DashboardView` to route directional and action keys to the active tab's `GameTable`, preserving text input focus and mouse interactions.

**Tech Stack:** Go 1.22+, Fyne v2 (`fyne.KeyEvent`, `widget.List`).

**Spec:** `docs/superpowers/specs/2026-12-21-gamepad-navigation-design.md`

## Global Constraints

- Go version: Go 1.22+.
- UI framework: Fyne v2 without additional CGO or external low-level system driver libraries.
- Strict TDD: all tests must run with `go test -v ./...` without requiring an active graphical desktop display.
- Governance: Follow repository standards in `AGENTS.md` and `CONSTITUTION.md` under task `DSW-011-gamepad-navigation`.

## Review Focus

- Empty list navigation: `FocusNext` and `FocusPrevious` must not panic when `FilteredItems` has length 0.
- Single item boundary: `FocusNext` on a 1-element list remains at index 0 without out-of-range errors.
- Lower/upper boundary clamping: pressing Up at index 0 stays at 0; pressing Down at index `len-1` stays at `len-1`.
- Selection toggle on unselected/empty list: `ToggleFocusedSelection` on empty or invalid index does nothing safely without panicking.
- Filter update focus reset: when `ApplyFilter` reduces item count below current `FocusedIndex`, index safely resets or clamps.

---

### Task 1: Governance & Task Specification Setup (DSW-011)

**Files:**
- Create: `specs/DSW-011-gamepad-navigation/spec.md`
- Create: `specs/DSW-011-gamepad-navigation/plan.md`
- Create: `specs/DSW-011-gamepad-navigation/tareas.md`

**Interfaces:**
- Consumes: `docs/superpowers/specs/2026-12-21-gamepad-navigation-design.md`
- Produces: Formal task tracking in `specs/DSW-011-gamepad-navigation/`

- [ ] **Step 1: Create spec.md, plan.md, and tareas.md**

Write specification and task tracking files aligning with DSW standards.

- [ ] **Step 2: Verify governance test passes**

Run: `go test -v ./test/... -run TestGovernance`
Expected: PASS

- [ ] **Step 3: Commit**

```bash
git add specs/DSW-011-gamepad-navigation/
git commit -m "docs(specs): add DSW-011 specification and task definitions"
```

---

### Task 2: Focus Management & Item Selection in `GameTable`

**Files:**
- Modify: `pkg/ui/game_table.go`
- Test: `pkg/ui/game_table_test.go`

**Interfaces:**
- Produces:
  - `GameTable.FocusedIndex int`
  - `GameTable.FocusNext()`
  - `GameTable.FocusPrevious()`
  - `GameTable.ToggleFocusedSelection()`
  - `GameTable.ResetFocus()`

- [ ] **Step 1: Write failing unit tests in `pkg/ui/game_table_test.go`**

```go
func TestGameTable_FocusNavigation(t *testing.T) {
    gt := NewGameTable(nil)
    items := []scanner.GameStorageItem{
        {AppID: "10", Name: "Game 1"},
        {AppID: "20", Name: "Game 2"},
    }
    gt.SetItems(items)
    
    // Initial focus should be 0
    if gt.FocusedIndex != 0 {
        t.Fatalf("expected initial FocusedIndex 0, got %d", gt.FocusedIndex)
    }

    gt.FocusNext()
    if gt.FocusedIndex != 1 {
        t.Fatalf("expected FocusedIndex 1 after FocusNext, got %d", gt.FocusedIndex)
    }

    // Upper bound clamp
    gt.FocusNext()
    if gt.FocusedIndex != 1 {
        t.Fatalf("expected FocusedIndex 1 clamped, got %d", gt.FocusedIndex)
    }

    gt.FocusPrevious()
    if gt.FocusedIndex != 0 {
        t.Fatalf("expected FocusedIndex 0 after FocusPrevious, got %d", gt.FocusedIndex)
    }

    // Lower bound clamp
    gt.FocusPrevious()
    if gt.FocusedIndex != 0 {
        t.Fatalf("expected FocusedIndex 0 clamped, got %d", gt.FocusedIndex)
    }
}

func TestGameTable_ToggleFocusedSelection(t *testing.T) {
    selectionChanged := false
    gt := NewGameTable(func() { selectionChanged = true })
    items := []scanner.GameStorageItem{
        {AppID: "10", Name: "Game 1", IsSelected: false},
    }
    gt.SetItems(items)

    gt.ToggleFocusedSelection()
    if !gt.FilteredItems[0].IsSelected {
        t.Fatalf("expected item to be selected")
    }
    if !selectionChanged {
        t.Fatalf("expected OnSelection callback to be invoked")
    }

    gt.ToggleFocusedSelection()
    if gt.FilteredItems[0].IsSelected {
        t.Fatalf("expected item to be deselected")
    }
}

func TestGameTable_FocusBoundaries_EmptyList(t *testing.T) {
    gt := NewGameTable(nil)
    gt.SetItems([]scanner.GameStorageItem{})
    
    gt.FocusNext()
    gt.FocusPrevious()
    gt.ToggleFocusedSelection()

    if gt.FocusedIndex != -1 {
        t.Fatalf("expected FocusedIndex -1 on empty table, got %d", gt.FocusedIndex)
    }
}
```

- [ ] **Step 2: Run tests to verify failure**

Run: `go test -v ./pkg/ui -run "TestGameTable_Focus.*|TestGameTable_ToggleFocusedSelection"`
Expected: FAIL (fields/methods undefined)

- [ ] **Step 3: Implement focus methods in `pkg/ui/game_table.go`**

Implement `FocusedIndex`, `FocusNext()`, `FocusPrevious()`, `ToggleFocusedSelection()`, and update `SetItems` and `ApplyFilter` to call `ResetFocus()`. Sync with `gt.List.Select(gt.FocusedIndex)` and `gt.List.ScrollTo(gt.FocusedIndex)` when valid.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test -v ./pkg/ui -run "TestGameTable_Focus.*|TestGameTable_ToggleFocusedSelection"`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add pkg/ui/game_table.go pkg/ui/game_table_test.go
git commit -m "feat(ui): implement keyboard and gamepad focus navigation in GameTable"
```

---

### Task 3: Global Key Event Dispatching in `DashboardView`

**Files:**
- Modify: `pkg/ui/dashboard.go`
- Test: `pkg/ui/dashboard_test.go` (create or extend)

**Interfaces:**
- Consumes:
  - `GameTable.FocusNext()`
  - `GameTable.FocusPrevious()`
  - `GameTable.ToggleFocusedSelection()`
- Produces:
  - `DashboardView.ActiveTable() *GameTable`
  - `DashboardView.HandleKeyEvent(key *fyne.KeyEvent) bool`
  - Integration with `w.Canvas().SetOnTypedKey`

- [ ] **Step 1: Write failing unit test for `HandleKeyEvent` in `pkg/ui/dashboard_test.go`**

```go
func TestDashboardView_HandleKeyEvent(t *testing.T) {
    // Test that Up/Down/Return/Space keys trigger table methods
    dv := &DashboardView{
        ShaderTable: NewGameTable(nil),
        CompatTable: NewGameTable(nil),
    }
    dv.ShaderTable.SetItems([]scanner.GameStorageItem{
        {AppID: "10", Name: "Game 1"},
        {AppID: "20", Name: "Game 2"},
    })

    // Down key moves focus to index 1
    handled := dv.HandleKeyEvent(&fyne.KeyEvent{Name: fyne.KeyDown})
    if !handled || dv.ActiveTable().FocusedIndex != 1 {
        t.Fatalf("expected Down key to be handled and move focus to 1")
    }

    // Up key moves focus back to index 0
    handled = dv.HandleKeyEvent(&fyne.KeyEvent{Name: fyne.KeyUp})
    if !handled || dv.ActiveTable().FocusedIndex != 0 {
        t.Fatalf("expected Up key to be handled and move focus to 0")
    }

    // Return key toggles selection
    handled = dv.HandleKeyEvent(&fyne.KeyEvent{Name: fyne.KeyReturn})
    if !handled || !dv.ActiveTable().FilteredItems[0].IsSelected {
        t.Fatalf("expected Return key to toggle selection")
    }

    // Space key toggles selection again
    handled = dv.HandleKeyEvent(&fyne.KeyEvent{Name: fyne.KeySpace})
    if !handled || dv.ActiveTable().FilteredItems[0].IsSelected {
        t.Fatalf("expected Space key to toggle selection back")
    }
}
```

- [ ] **Step 2: Run test to verify failure**

Run: `go test -v ./pkg/ui -run TestDashboardView_HandleKeyEvent`
Expected: FAIL (`HandleKeyEvent` undefined)

- [ ] **Step 3: Implement `ActiveTable()` and `HandleKeyEvent()` in `pkg/ui/dashboard.go`**

Route `fyne.KeyUp`, `fyne.KeyDown`, `fyne.KeyReturn`, `fyne.KeySpace` to active table methods. Set `d.Window.Canvas().SetOnTypedKey(func(ev *fyne.KeyEvent) { d.HandleKeyEvent(ev) })` inside `BuildUI()` if `d.Window != nil`.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test -v ./pkg/ui -run TestDashboardView_HandleKeyEvent`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add pkg/ui/dashboard.go pkg/ui/dashboard_test.go
git commit -m "feat(ui): hook global key events for gamepad navigation in DashboardView"
```

---

### Task 4: Full Suite Verification & Closure Documentation

**Files:**
- Create: `tracing/tasks/DSW-011_closure.md`
- Modify: `specs/DSW-011-gamepad-navigation/tareas.md`

- [ ] **Step 1: Run full test suite and race detector**

Run: `go test -race -v ./...`
Expected: PASS with 0 race warnings.

- [ ] **Step 2: Generate `tracing/tasks/DSW-011_closure.md` and mark tareas.md completed**

Update task states with evidence of test execution.

- [ ] **Step 3: Commit**

```bash
git add tracing/tasks/DSW-011_closure.md specs/DSW-011-gamepad-navigation/tareas.md
git commit -m "docs(tracing): close DSW-011 gamepad navigation task"
```

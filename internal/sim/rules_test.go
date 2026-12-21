package sim

import "testing"

func TestGunpowderFallsLikeSand(t *testing.T) {
	g := NewGrid(3, 5, 1)
	g.Set(1, 0, Gunpowder)
	g.Step()
	if got := g.At(1, 1); got != Gunpowder {
		t.Fatalf("expected gunpowder at (1,1), got %s", got)
	}
}

func TestGasRises(t *testing.T) {
	g := NewGrid(3, 5, 1)
	g.Set(1, 3, Gas)
	g.Step()
	if got := g.At(1, 2); got != Gas {
		t.Fatalf("expected gas at (1,2), got %s", got)
	}
}

func TestGasBubblesUpThroughWater(t *testing.T) {
	g := NewGrid(1, 3, 1)
	g.Set(0, 2, Gas)
	g.Set(0, 1, Water)
	g.Step()
	if g.At(0, 1) != Gas || g.At(0, 2) != Water {
		t.Fatalf("expected gas/water swap, got %s/%s", g.At(0, 1), g.At(0, 2))
	}
}

func TestGasSpreadsAlongCeiling(t *testing.T) {
	g := NewGrid(21, 4, 1)
	for x := 7; x <= 13; x++ {
		g.Set(x, 0, Gas)
	}
	for i := 0; i < 40; i++ {
		g.Step()
	}
	if got := g.Count(Gas); got != 7 {
		t.Fatalf("expected 7 gas cells, got %d", got)
	}
	minX, maxX := 21, -1
	for x := 0; x < 21; x++ {
		for y := 0; y < 4; y++ {
			if g.At(x, y) == Gas {
				minX = min(minX, x)
				maxX = max(maxX, x)
			}
		}
	}
	if minX > 7 || maxX < 13 {
		t.Fatalf("expected gas to spread past x=7..13, got %d..%d", minX, maxX)
	}
}

func TestFireBurnsOut(t *testing.T) {
	g := NewGrid(3, 3, 1)
	g.Set(1, 1, Fire)
	for i := 0; i < 100; i++ {
		g.Step()
	}
	if got := g.Count(Fire); got != 0 {
		t.Fatalf("expected fire to burn out, %d left", got)
	}
}

func TestFireIgnitesGas(t *testing.T) {
	g := NewGrid(1, 4, 1)
	g.Set(0, 3, Wall)
	g.Set(0, 2, Fire)
	g.Set(0, 1, Gas)
	g.Step()
	if got := g.At(0, 1); got != Fire {
		t.Fatalf("expected gas to ignite into fire, got %s", got)
	}
}

func TestFireIgnitesGunpowder(t *testing.T) {
	g := NewGrid(1, 4, 1)
	g.Set(0, 3, Wall)
	g.Set(0, 2, Fire)
	g.Set(0, 1, Gunpowder)
	g.Step()
	if got := g.At(0, 1); got != Fire {
		t.Fatalf("expected gunpowder to ignite into fire, got %s", got)
	}
}

func TestGunpowderPileBurnsOut(t *testing.T) {
	g := gridWithFloor(5, 6)
	for x := 1; x <= 3; x++ {
		for y := 3; y <= 4; y++ {
			g.Set(x, y, Gunpowder)
		}
	}
	g.Set(0, 4, Fire)
	for i := 0; i < 300; i++ {
		g.Step()
	}
	if got := g.Count(Gunpowder); got != 0 {
		t.Fatalf("expected all gunpowder to burn, %d left", got)
	}
	if got := g.Count(Fire); got != 0 {
		t.Fatalf("expected all fire to burn out, %d left", got)
	}
}

func TestWaterExtinguishesFire(t *testing.T) {
	g := NewGrid(1, 4, 1)
	g.Set(0, 3, Wall)
	g.Set(0, 2, Water)
	g.Set(0, 1, Fire)
	g.Step()
	if got := g.At(0, 1); got != Empty {
		t.Fatalf("expected fire put out, got %s", got)
	}
	if got := g.At(0, 2); got != Water {
		t.Fatalf("expected water to remain, got %s", got)
	}
}

func TestFireDoesNotBurnAcid(t *testing.T) {
	g := NewGrid(1, 4, 1)
	g.Set(0, 3, Wall)
	g.Set(0, 2, Acid)
	g.Set(0, 1, Fire)
	g.Step()
	if g.At(0, 2) != Acid && g.At(0, 1) != Acid {
		t.Fatalf("acid should survive fire, got %s/%s", g.At(0, 1), g.At(0, 2))
	}
}

func TestAcidDissolvesWall(t *testing.T) {
	g := NewGrid(3, 4, 1)
	for x := 0; x < 3; x++ {
		g.Set(x, 3, Wall)
	}
	g.Set(0, 2, Wall)
	g.Set(2, 2, Wall)
	g.Set(1, 2, Acid)
	for i := 0; i < 2000; i++ {
		g.Step()
	}
	if g.At(0, 2) == Wall && g.At(2, 2) == Wall {
		t.Fatal("expected acid to dissolve an adjacent wall")
	}
	if got := g.Count(Acid); got != 1 {
		t.Fatalf("expected one acid cell to remain, got %d", got)
	}
}

func TestAcidDissolvesSand(t *testing.T) {
	g := NewGrid(1, 4, 1)
	g.Set(0, 3, Wall)
	g.Set(0, 2, Sand)
	g.Set(0, 1, Acid)
	for i := 0; i < 500; i++ {
		g.Step()
	}
	if got := g.Count(Sand); got != 0 {
		t.Fatalf("expected sand dissolved, %d left", got)
	}
	if got := g.Count(Acid); got != 1 {
		t.Fatalf("expected acid to remain, got %d", got)
	}
}

func TestAcidNotSpentWithoutTargets(t *testing.T) {
	g := gridWithFloor(5, 4)
	g.Set(2, 2, Acid)
	for i := 0; i < 100; i++ {
		g.Step()
	}
	if got := g.Count(Acid); got != 1 {
		t.Fatalf("acid should survive without targets, got %d", got)
	}
}

func TestAcidRunsOutAfterDissolving(t *testing.T) {
	g := NewGrid(9, 9, 3)
	for y := 0; y < 9; y++ {
		for x := 0; x < 9; x++ {
			g.Set(x, y, Wall)
		}
	}
	g.Set(4, 4, Acid)
	for i := 0; i < 30000 && g.Count(Acid) > 0; i++ {
		g.Step()
	}
	if got := g.Count(Acid); got != 0 {
		t.Fatalf("expected acid to be used up after dissolving, %d left", got)
	}
}

func TestAcidKeepsPotencyWhenDisplaced(t *testing.T) {
	g := NewGrid(1, 3, 1)
	g.Set(0, 2, Gas)
	g.Set(0, 1, Acid)
	g.Step()
	if got := g.At(0, 2); got != Acid {
		t.Fatalf("expected acid pushed to (0,2), got %s", got)
	}
	if got := g.life[2]; got != acidPotency {
		t.Fatalf("acid lost potency when displaced: got %d, want %d", got, acidPotency)
	}
}

func TestElementNames(t *testing.T) {
	names := map[Element]string{
		Empty: "empty", Sand: "sand", Water: "water", Wall: "wall",
		Fire: "fire", Gas: "gas", Gunpowder: "gunpowder", Acid: "acid",
	}
	for e, want := range names {
		if got := e.String(); got != want {
			t.Fatalf("%d.String() = %q, want %q", e, got, want)
		}
	}
	if got := Element(99).String(); got != "unknown" {
		t.Fatalf("unknown element name = %q", got)
	}
}

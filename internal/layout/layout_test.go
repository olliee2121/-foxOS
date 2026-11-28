package layout

import "testing"

func TestBuild(t *testing.T) {
	p, err := Build(128 * GiB)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Partitions) != 7 {
		t.Fatalf("expected 7 partitions, got %d", len(p.Partitions))
	}
	var total uint64
	for _, part := range p.Partitions {
		total += part.SizeBytes
	}
	if total != p.DiskBytes {
		t.Fatalf("partition bytes %d != disk bytes %d", total, p.DiskBytes)
	}
	if !p.Partitions[6].Encrypted {
		t.Fatal("data partition must be encrypted")
	}
	if p.Partitions[2].GPTType != "root-x86-64-verity" || p.Partitions[4].GPTType != "root-x86-64-verity" {
		t.Fatal("both system slots must have separate verity hash partitions")
	}
}
func TestTooSmall(t *testing.T) {
	if _, err := Build(32 * GiB); err == nil {
		t.Fatal("expected small disk rejection")
	}
}

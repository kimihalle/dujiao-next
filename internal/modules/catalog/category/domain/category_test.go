package categorydomain

import "testing"

func TestResolveEffectiveIconsInheritsWithoutOverwritingOwnIcon(t *testing.T) {
	categories := []Category{
		{ID: 1, ParentID: 0, Icon: "/icons/social.svg"},
		{ID: 2, ParentID: 1},
		{ID: 3, ParentID: 2, Icon: "/icons/custom.svg"},
	}

	ResolveEffectiveIcons(categories)

	if got := categories[0].EffectiveIcon; got != "" {
		t.Fatalf("root category should not need an inherited icon, got %q", got)
	}
	if got := categories[1].EffectiveIcon; got != "/icons/social.svg" {
		t.Fatalf("child should inherit parent icon, got %q", got)
	}
	if got := categories[2].EffectiveIcon; got != "" {
		t.Fatalf("category with its own icon should not have an inherited icon, got %q", got)
	}
	if categories[2].Icon != "/icons/custom.svg" {
		t.Fatalf("own icon was changed to %q", categories[2].Icon)
	}
}

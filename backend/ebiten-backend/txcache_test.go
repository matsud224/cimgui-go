package ebitenbackend

import (
	"testing"

	"github.com/AllenDang/cimgui-go/imgui"
)

func TestTextureCacheNextIDIsNotReused(t *testing.T) {
	cache := NewCache().(*textureCache)

	firstID := imgui.TextureID(cache.NextId())
	cache.SetTexture(firstID, nil)
	secondID := imgui.TextureID(cache.NextId())
	cache.SetTexture(secondID, nil)

	cache.RemoveTexture(firstID)
	thirdID := imgui.TextureID(cache.NextId())

	if thirdID == firstID || thirdID == secondID {
		t.Fatalf("NextId() reused texture ID %d after a removal", thirdID)
	}
	if thirdID != 4 {
		t.Fatalf("NextId() = %d, want 4", thirdID)
	}
}

func TestTextureCacheAcknowledgesDestroy(t *testing.T) {
	cache := NewCache().(*textureCache)
	tex := imgui.NewTextureData()
	t.Cleanup(tex.Destroy)

	id := imgui.TextureID(cache.NextId())
	cache.SetTexture(id, nil)
	tex.SetTexID(id)
	tex.SetStatus(imgui.TextureStatusWantDestroy)

	cache.UpdateTexture(*tex)

	if _, ok := cache.cache[id]; ok {
		t.Fatalf("destroyed texture ID %d is still cached", id)
	}
	if got := tex.TexID(); got != imgui.TextureID(0) {
		t.Fatalf("TexID() = %d after destroy, want 0", got)
	}
	if got := tex.Status(); got != imgui.TextureStatusDestroyed {
		t.Fatalf("Status() = %v after destroy, want TextureStatusDestroyed", got)
	}
}

func TestTextureCacheAcknowledgesUpdate(t *testing.T) {
	cache := NewCache().(*textureCache)
	tex := imgui.NewTextureData()
	t.Cleanup(tex.Destroy)

	tex.Create(imgui.TextureFormatRGBA32, 1, 1)
	id := imgui.TextureID(cache.NextId())
	tex.SetTexID(id)
	tex.SetStatus(imgui.TextureStatusWantUpdates)

	cache.UpdateTexture(*tex)

	if got := tex.Status(); got != imgui.TextureStatusOK {
		t.Fatalf("Status() = %v after update, want TextureStatusOK", got)
	}
	if _, ok := cache.cache[id]; !ok {
		t.Fatalf("updated texture ID %d was not cached", id)
	}
}

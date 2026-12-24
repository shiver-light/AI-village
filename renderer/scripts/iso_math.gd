class_name IsoMath
extends RefCounted

const TILE_WIDTH := 64.0
const TILE_HEIGHT := 32.0

static func world_to_screen(wx: float, wy: float) -> Vector2:
	return Vector2(
		(wx - wy) * (TILE_WIDTH * 0.5),
		(wx + wy) * (TILE_HEIGHT * 0.5)
	)

static func screen_to_world(sx: float, sy: float) -> Vector2:
	var half_w := TILE_WIDTH * 0.5
	var half_h := TILE_HEIGHT * 0.5
	var wx := (sx / half_w + sy / half_h) * 0.5
	var wy := (sy / half_h - sx / half_w) * 0.5
	return Vector2(wx, wy)

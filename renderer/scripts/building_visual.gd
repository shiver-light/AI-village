class_name BuildingVisual
extends Node2D

var building_data: Dictionary = {}
var is_night: bool = false
var selected: bool = false
var hovered: bool = false
var indoor_count: int = 0
var _font: Font

func _ready() -> void:
	_font = ThemeDB.fallback_font

func setup(data: Dictionary) -> void:
	building_data = data
	var pos: Dictionary = data.get("position", {})
	var fp: Dictionary = data.get("footprint", {})
	var cx := float(pos.get("x", 0)) + float(fp.get("w", 3)) * 0.5
	var cy := float(pos.get("y", 0)) + float(fp.get("h", 3)) * 0.5
	position = IsoMath.world_to_screen(cx, cy)
	z_index = int(position.y)
	queue_redraw()

func set_night(night: bool) -> void:
	if is_night != night:
		is_night = night
		queue_redraw()

func _draw() -> void:
	var fp: Dictionary = building_data.get("footprint", {})
	var fw := float(fp.get("w", 3))
	var fh := float(fp.get("h", 3))
	var btype := str(building_data.get("type", "house"))

	# Compute 4 corners of footprint in local coordinates relative to center
	var hw := fw * 0.5
	var hh := fh * 0.5
	var c_top := IsoMath.world_to_screen(-hw, -hh)
	var c_right := IsoMath.world_to_screen(hw, -hh)
	var c_bot := IsoMath.world_to_screen(hw, hh)
	var c_left := IsoMath.world_to_screen(-hw, hh)

	var wall_h := 34.0
	if btype == "tea_house" or btype == "market" or btype == "library":
		wall_h = 42.0

	# Ground shadow
	var shadow := PackedVector2Array([
		c_left + Vector2(6, 4),
		c_bot + Vector2(10, 6),
		c_right + Vector2(12, 4),
		c_top + Vector2(6, 2),
	])
	draw_colored_polygon(shadow, Color("#283B43", 0.22))

	# Stone foundation base
	var base_h := 6.0
	var base_left := PackedVector2Array([c_left, c_bot, c_bot + Vector2(0, -base_h), c_left + Vector2(0, -base_h)])
	var base_right := PackedVector2Array([c_bot, c_right, c_right + Vector2(0, -base_h), c_bot + Vector2(0, -base_h)])
	draw_colored_polygon(base_left, Color("#9EA095"))
	draw_colored_polygon(base_right, Color("#888A80"))

	# Walls (left = shaded plaster, right = sunlit plaster)
	var wall_left_col := Color("#DCD6C8")
	var wall_right_col := Color("#EFEAE0")
	if btype == "workshop":
		wall_left_col = Color("#B8A58A")
		wall_right_col = Color("#C9B89E")

	var w_left := PackedVector2Array([
		c_left + Vector2(0, -base_h),
		c_bot + Vector2(0, -base_h),
		c_bot + Vector2(0, -base_h - wall_h),
		c_left + Vector2(0, -base_h - wall_h),
	])
	var w_right := PackedVector2Array([
		c_bot + Vector2(0, -base_h),
		c_right + Vector2(0, -base_h),
		c_right + Vector2(0, -base_h - wall_h),
		c_bot + Vector2(0, -base_h - wall_h),
	])
	draw_colored_polygon(w_left, wall_left_col)
	draw_colored_polygon(w_right, wall_right_col)

	# Timber frame outlines
	var timber := Color("#80634D")
	draw_polyline(w_left + PackedVector2Array([w_left[0]]), timber, 1.5)
	draw_polyline(w_right + PackedVector2Array([w_right[0]]), timber, 1.5)

	# Door on front-left wall
	var door_mid := (c_left + c_bot) * 0.5 + Vector2(0, -base_h)
	var door_poly := PackedVector2Array([
		door_mid + Vector2(-6, -3),
		door_mid + Vector2(6, 3),
		door_mid + Vector2(6, -18),
		door_mid + Vector2(-6, -24),
	])
	draw_colored_polygon(door_poly, Color("#6D513D"))

	# Windows on right wall (glow warm at night!)
	var win_col := Color("#4B5B5E")
	if is_night:
		win_col = Color("#EBC58B")
	var win_mid := (c_bot + c_right) * 0.5 + Vector2(0, -base_h - 14)
	var win_poly := PackedVector2Array([
		win_mid + Vector2(-7, 3),
		win_mid + Vector2(7, -4),
		win_mid + Vector2(7, -15),
		win_mid + Vector2(-7, -8),
	])
	draw_colored_polygon(win_poly, win_col)
	draw_polyline(win_poly + PackedVector2Array([win_poly[0]]), timber, 1.2)

	# Pitched Roof
	var roof_base_offset := Vector2(0, -base_h - wall_h)
	var ridge_top := (c_top + c_right) * 0.5 + roof_base_offset + Vector2(0, -24)
	var ridge_bot := (c_left + c_bot) * 0.5 + roof_base_offset + Vector2(0, -24)

	var roof_col := Color("#585D58")
	if btype == "tea_house":
		roof_col = Color("#496454")
	elif btype == "library":
		roof_col = Color("#4D595E")

	var r_left := PackedVector2Array([
		c_left + roof_base_offset + Vector2(-4, 2),
		c_bot + roof_base_offset + Vector2(0, 4),
		ridge_bot,
		ridge_top,
	])
	var r_right := PackedVector2Array([
		c_bot + roof_base_offset + Vector2(0, 4),
		c_right + roof_base_offset + Vector2(4, 2),
		ridge_top,
		ridge_bot,
	])
	draw_colored_polygon(r_left, roof_col.darkened(0.08))
	draw_colored_polygon(r_right, roof_col.lightened(0.06))
	draw_polyline(r_left + PackedVector2Array([r_left[0]]), Color("#343D35", 0.7), 1.4)
	draw_polyline(r_right + PackedVector2Array([r_right[0]]), Color("#343D35", 0.7), 1.4)

	if selected or hovered:
		var nm := str(building_data.get("name", ""))
		var tw := _font.get_string_size(nm, HORIZONTAL_ALIGNMENT_CENTER, -1, 13).x
		var rect := Rect2(-tw * 0.5 - 6, ridge_bot.y - 26, tw + 12, 18)
		draw_rect(rect, Color("#F2EEE3", 0.90))
		draw_rect(rect, Color("#343D35", 0.6), false, 1.0)
		draw_string(_font, Vector2(-tw * 0.5, ridge_bot.y - 12), nm, HORIZONTAL_ALIGNMENT_LEFT, -1, 13, Color("#343D35"))

class_name AgentVisual
extends Node2D

var agent_id: String = ""
var agent_data: Dictionary = {}
var show_name_forced: bool = false
var hovered: bool = false
var selected: bool = false

# Interpolated world coordinates
var world_x: float = 30.0
var world_y: float = 28.0
var is_indoors: bool = false
var building_id: String = ""
var current_action_type: String = "Idle"
var interaction_id: String = ""
var show_social_bubbles: bool = true
var is_speaking: bool = false

# Movement interpolation state from Go
var path_points: Array = []
var segment_durations: Array = []
var action_start_time: int = 0
var action_arrive_time: int = 0
var facing_x: float = 1.0

var _anim_time: float = 0.0
var _is_moving: bool = false
var _font: Font

func _ready() -> void:
	_font = ThemeDB.fallback_font

func update_from_snapshot(data: Dictionary) -> void:
	agent_data = data
	agent_id = str(data.get("id", ""))
	world_x = float(data.get("x", world_x))
	world_y = float(data.get("y", world_y))
	is_indoors = bool(data.get("indoors", false))
	building_id = str(data.get("building_id", ""))
	interaction_id = str(data.get("interaction_id", ""))
	var fx := float(data.get("facing_x", 0.0))
	if fx != 0.0:
		facing_x = 1.0 if fx >= 0.0 else -1.0

	var act = data.get("current_action", null)
	if typeof(act) == TYPE_DICTIONARY:
		apply_action(act)
	else:
		current_action_type = "Idle"
		path_points.clear()
		segment_durations.clear()
		_is_moving = false

	position = IsoMath.world_to_screen(world_x, world_y)
	z_index = int(position.y)
	queue_redraw()

func apply_action(act: Dictionary) -> void:
	current_action_type = str(act.get("type", "Idle"))
	action_start_time = int(act.get("start_time", 0))
	action_arrive_time = int(act.get("arrive_time", 0))
	path_points = act.get("path", [])
	segment_durations = act.get("segment_durations", [])

func interpolate_at_world_time(sim_time: float, delta: float, paused: bool) -> void:
	if not paused:
		_anim_time += delta

	_is_moving = false
	if path_points.size() >= 2 and sim_time < float(action_arrive_time):
		var elapsed := sim_time - float(action_start_time)
		if elapsed >= 0.0:
			var acc := 0.0
			for i in range(segment_durations.size()):
				var dur := float(segment_durations[i])
				if elapsed <= acc + dur or i == segment_durations.size() - 1:
					var t := 0.0
					if dur > 0.0:
						t = clampf((elapsed - acc) / dur, 0.0, 1.0)
					var p0: Dictionary = path_points[i]
					var p1: Dictionary = path_points[i + 1]
					var x0 := float(p0.get("x", world_x))
					var y0 := float(p0.get("y", world_y))
					var x1 := float(p1.get("x", world_x))
					var y1 := float(p1.get("y", world_y))
					world_x = lerpf(x0, x1, t)
					world_y = lerpf(y0, y1, t)
					var s0 := IsoMath.world_to_screen(x0, y0)
					var s1 := IsoMath.world_to_screen(x1, y1)
					if absf(s1.x - s0.x) > 0.1:
						facing_x = 1.0 if s1.x >= s0.x else -1.0
					_is_moving = true
					break
				acc += dur
	elif path_points.size() >= 1 and sim_time >= float(action_arrive_time):
		var last: Dictionary = path_points[path_points.size() - 1]
		world_x = float(last.get("x", world_x))
		world_y = float(last.get("y", world_y))

	position = IsoMath.world_to_screen(world_x, world_y)
	z_index = int(position.y)
	queue_redraw()

func _draw() -> void:
	if is_indoors:
		# Subtle indoor indicator if selected
		if selected:
			draw_arc(Vector2(0, -10), 14.0, 0, TAU, 24, Color("#EBC58B", 0.7), 2.0)
		return

	var app: Dictionary = agent_data.get("appearance", {})
	var cloth_col := Color(str(app.get("clothing_color", "#6E7F6B")))
	var hair_col := Color(str(app.get("hair_color", "#2C2E2B")))
	var h_scale := float(app.get("height", 1.0))
	var accessory := str(app.get("accessory", "none"))

	var breath := sin(_anim_time * 2.5) * 0.8
	var stride := 0.0
	var bob := 0.0
	if _is_moving:
		stride = sin(_anim_time * 9.0) * 4.0
		bob = absf(sin(_anim_time * 9.0)) * 2.0
	elif current_action_type == "Work" or current_action_type == "Farm" or current_action_type == "Fish":
		bob = sin(_anim_time * 4.0) * 1.2

	# Selection / hover ring
	if selected:
		draw_arc(Vector2(0, 0), 13.0, 0, TAU, 24, Color("#EBC58B", 0.9), 2.0)
	elif hovered:
		draw_arc(Vector2(0, 0), 11.0, 0, TAU, 24, Color("#F2EEE3", 0.75), 1.5)

	# Ground shadow
	draw_set_transform(Vector2.ZERO, 0, Vector2(1.0, 0.5))
	draw_circle(Vector2(0, 0), 8.0, Color(0.16, 0.22, 0.20, 0.30))
	draw_set_transform(Vector2.ZERO, 0, Vector2.ONE)

	var sy := -bob * h_scale
	# Legs
	var leg_col := Color("#3E433E")
	draw_line(Vector2(-2.5, -8 * h_scale), Vector2(-2.5 + stride * 0.5, 0), leg_col, 2.5)
	draw_line(Vector2(2.5, -8 * h_scale), Vector2(2.5 - stride * 0.5, 0), leg_col, 2.5)

	# Torso / Coat
	var torso_top := -20.0 * h_scale + sy + breath * 0.5
	var torso_bot := -7.0 * h_scale + sy
	var body_poly := PackedVector2Array([
		Vector2(-5.5, torso_top),
		Vector2(5.5, torso_top),
		Vector2(6.5, torso_bot),
		Vector2(-6.5, torso_bot),
	])
	draw_colored_polygon(body_poly, cloth_col)
	draw_polyline(body_poly + PackedVector2Array([body_poly[0]]), Color("#343D35", 0.55), 1.0)

	# Arms
	var arm_swing := stride * 0.6
	draw_line(Vector2(-5.5, torso_top + 2), Vector2(-7.0 - arm_swing * 0.3, torso_bot - 1), cloth_col.darkened(0.15), 2.2)
	draw_line(Vector2(5.5, torso_top + 2), Vector2(7.0 + arm_swing * 0.3, torso_bot - 1), cloth_col.darkened(0.15), 2.2)

	# Head
	var head_center := Vector2(0, torso_top - 5.5)
	draw_circle(head_center, 5.2, Color("#EFE2CF"))
	draw_arc(head_center, 5.2, 0, TAU, 16, Color("#343D35", 0.45), 1.0)

	# Hair
	draw_arc(head_center + Vector2(0, -1.0), 5.3, PI, TAU, 12, hair_col, 3.2)

	# Accessories
	if accessory == "straw_hat" or accessory == "bamboo_hat":
		var hat_poly := PackedVector2Array([
			Vector2(-9, head_center.y - 2),
			Vector2(0, head_center.y - 8),
			Vector2(9, head_center.y - 2),
		])
		draw_colored_polygon(hat_poly, Color("#C9B382"))
		draw_polyline(hat_poly, Color("#80634D"), 1.0)
	elif accessory == "scarf":
		draw_line(Vector2(-4, torso_top), Vector2(4, torso_top + 1), Color("#B87A62"), 2.5)
	elif accessory == "apron":
		draw_rect(Rect2(-4, torso_top + 4, 8, 8), Color("#F2EEE3", 0.85))

	# Nameplate on hover or F2
	if hovered or show_name_forced or selected:
		var nm := str(agent_data.get("name", agent_id))
		var tw := _font.get_string_size(nm, HORIZONTAL_ALIGNMENT_CENTER, -1, 13).x
		var bg_rect := Rect2(-tw * 0.5 - 6, torso_top - 30, tw + 12, 18)
		draw_rect(bg_rect, Color("#F2EEE3", 0.88))
		draw_rect(bg_rect, Color("#343D35", 0.5), false, 1.0)
		draw_string(_font, Vector2(-tw * 0.5, torso_top - 16), nm, HORIZONTAL_ALIGNMENT_LEFT, -1, 13, Color("#343D35"))

	# Original vector social bubble (no Emoji font dependency)
	if show_social_bubbles and interaction_id != "":
		_draw_social_bubble(Vector2(0, torso_top - 34))

func _draw_social_bubble(origin: Vector2) -> void:
	var b_rect := Rect2(origin.x - 12, origin.y - 12, 24, 14)
	var bg := Color("#F2EEE3", 0.90)
	var border := Color("#343D35", 0.65)
	if current_action_type == "Argue":
		bg = Color("#E7C6C0", 0.92)
		border = Color("#8C3B35", 0.85)
	elif current_action_type == "ExpressInterest" or current_action_type == "Comfort":
		bg = Color("#F2E0DE", 0.92)
	draw_rect(b_rect, bg)
	draw_rect(b_rect, border, false, 1.0)
	if current_action_type == "Argue":
		draw_line(origin + Vector2(0, -9), origin + Vector2(0, -3), Color("#8C3B35"), 2.0)
		draw_circle(origin + Vector2(0, -0.5), 1.2, Color("#8C3B35"))
	else:
		for i in range(-1, 2):
			var phase := sin(_anim_time * 5.0 + float(i) * 1.1) * 1.0
			draw_circle(origin + Vector2(float(i) * 5.5, -5.0 + phase), 1.5, Color("#343D35", 0.8))

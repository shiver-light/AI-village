class_name WorldRenderer
extends Node2D

@onready var terrain_layer: Node2D = $Terrain
@onready var entities_layer: Node2D = $Entities
@onready var path_overlay: Node2D = $PathOverlay
@onready var lighting_modulate: CanvasModulate = $LightingModulate
@onready var rain_particles: GPUParticles2D = $Environment/Rain
@onready var mist_rect: ColorRect = $Environment/MistLayer/MistRect
@onready var camera: Camera2D = $Camera2D
@onready var ws_client: WorldWSClient = $WSClient
@onready var ui: UIController = $UI

var map_data: Dictionary = {}
var building_nodes: Dictionary = {} # id -> BuildingVisual
var agent_nodes: Dictionary = {}    # id -> AgentVisual
var tree_nodes: Array = []

var world_seconds: float = 21600.0
var time_scale: float = 60.0
var is_paused: bool = false
var current_weather: String = "clear"
var current_day: int = 1
var current_season: String = "spring"
var current_phase: String = "morning"

var show_all_names: bool = false
var show_paths: bool = false
var show_interaction_lines: bool = false
var show_perception_overlay: bool = false
var show_social_bubbles: bool = true
var selected_agent_id: String = ""
var selected_building_id: String = ""
var follow_agent_id: String = ""

var latest_relationships: Array = []
var latest_interactions: Array = []
var latest_commitments: Array = []
var latest_perceptions: Dictionary = {}

var _dragging: bool = false
var _drag_moved: bool = false
var _last_mouse: Vector2 = Vector2.ZERO
var _anim_clock: float = 0.0
var _latest_snapshot: Dictionary = {}

func _ready() -> void:
	_load_map()
	_build_terrain_mesh()
	_build_entities()
	_center_camera()

	ws_client.connected.connect(_on_ws_connected)
	ws_client.disconnected.connect(_on_ws_disconnected)
	ws_client.snapshot_received.connect(_on_snapshot)
	ws_client.time_synced.connect(_on_time_sync)
	ws_client.agents_synced.connect(_on_agents_sync)
	ws_client.action_updated.connect(_on_action_updated)
	ws_client.event_received.connect(_on_event_received)
	ws_client.weather_changed.connect(_on_weather_changed)
	ws_client.speed_or_pause_changed.connect(_on_speed_pause_changed)
	ws_client.interaction_event.connect(_on_interaction_event)
	ws_client.relationship_updated.connect(_on_relationship_updated)
	ws_client.commitment_updated.connect(_on_commitment_updated)

	terrain_layer.draw.connect(_draw_terrain)
	path_overlay.draw.connect(_draw_paths)

func _load_map() -> void:
	var candidates := [
		ProjectSettings.globalize_path("res://../configs/map.json"),
		"../configs/map.json",
		"configs/map.json",
	]
	for p in candidates:
		if FileAccess.file_exists(p):
			var txt := FileAccess.get_file_as_string(p)
			var parsed = JSON.parse_string(txt)
			if typeof(parsed) == TYPE_DICTIONARY:
				map_data = parsed
				return

func _build_terrain_mesh() -> void:
	terrain_layer.queue_redraw()

func _build_entities() -> void:
	if map_data.is_empty():
		return

	# Buildings
	for b in map_data.get("buildings", []):
		var bv := BuildingVisual.new()
		entities_layer.add_child(bv)
		bv.setup(b)
		building_nodes[str(b.get("id", ""))] = bv

	# Benches
	for bn in map_data.get("benches", []):
		var pos: Dictionary = bn.get("position", {})
		var node := Node2D.new()
		var p := IsoMath.world_to_screen(float(pos.get("x", 0)) + 0.5, float(pos.get("y", 0)) + 0.5)
		node.position = p
		node.z_index = int(p.y)
		node.draw.connect(func():
			node.draw_rect(Rect2(-8, -6, 16, 4), Color("#80634D"))
			node.draw_line(Vector2(-6, -2), Vector2(-6, 2), Color("#5B4535"), 2.0)
			node.draw_line(Vector2(6, -2), Vector2(6, 2), Color("#5B4535"), 2.0)
		)
		entities_layer.add_child(node)

	# Trees & Rocks
	for dec in map_data.get("decorations", []):
		var dx := float(dec.get("x", 0)) + 0.5
		var dy := float(dec.get("y", 0)) + 0.5
		var kind := str(dec.get("type", "tree"))
		var node := Node2D.new()
		var p := IsoMath.world_to_screen(dx, dy)
		node.position = p
		node.z_index = int(p.y)
		if kind == "rock":
			node.draw.connect(func():
				node.draw_colored_polygon(PackedVector2Array([
					Vector2(-7, 0), Vector2(-4, -7), Vector2(4, -6), Vector2(8, 1)
				]), Color("#979488"))
			)
		else:
			var is_pine := (kind == "pine_tree")
			node.draw.connect(func():
				# Shadow
				node.draw_circle(Vector2(2, 1), 7.0, Color("#283B43", 0.22))
				# Trunk
				node.draw_line(Vector2(0, 0), Vector2(0, -14), Color("#735742"), 3.0)
				# Foliage
				if is_pine:
					node.draw_colored_polygon(PackedVector2Array([
						Vector2(-10, -12), Vector2(0, -34), Vector2(10, -12)
					]), Color("#344D40"))
					node.draw_colored_polygon(PackedVector2Array([
						Vector2(-8, -20), Vector2(0, -40), Vector2(8, -20)
					]), Color("#496454"))
				else:
					node.draw_circle(Vector2(0, -22), 11.0, Color("#496454"))
					node.draw_circle(Vector2(-4, -24), 7.0, Color("#607B63", 0.8))
			)
			tree_nodes.append(node)
		entities_layer.add_child(node)

func _draw_terrain() -> void:
	if map_data.is_empty():
		return
	var tiles: Array = map_data.get("tiles", [])
	var h := tiles.size()
	for y in range(h):
		var row: Array = tiles[y]
		var w := row.size()
		for x in range(w):
			var t := str(row[x])
			var col := Color("#87977A") # grass
			match t:
				"forest_floor":
					col = Color("#657B63")
				"road":
					col = Color("#C9C2AD")
				"plaza":
					col = Color("#D2CBB8")
				"dirt":
					col = Color("#B8A58A")
				"water":
					var shimmer := sin(_anim_clock * 2.2 + float(x) * 0.6) * 0.03
					col = Color("#829F9C").lightened(shimmer)
				"bridge":
					col = Color("#80634D")
				"farmland":
					col = Color("#9B8E6E") if ((x + y) % 2 == 0) else Color("#8E8162")
			var p0 := IsoMath.world_to_screen(x, y)
			var p1 := IsoMath.world_to_screen(x + 1, y)
			var p2 := IsoMath.world_to_screen(x + 1, y + 1)
			var p3 := IsoMath.world_to_screen(x, y + 1)
			var poly := PackedVector2Array([p0, p1, p2, p3])
			terrain_layer.draw_colored_polygon(poly, col)
			if t == "road" or t == "plaza":
				terrain_layer.draw_polyline(poly + PackedVector2Array([p0]), Color("#B8A58A", 0.35), 1.0)

func _draw_paths() -> void:
	if show_paths:
		for id in agent_nodes:
			var av: AgentVisual = agent_nodes[id]
			if av.path_points.size() < 2:
				continue
			var pts := PackedVector2Array()
			for pt in av.path_points:
				pts.append(IsoMath.world_to_screen(float(pt.get("x", 0)) + 0.5, float(pt.get("y", 0)) + 0.5))
			path_overlay.draw_polyline(pts, Color("#EBC58B", 0.75), 2.0)

	if show_interaction_lines:
		for in_obj in latest_interactions:
			var parts: Array = in_obj.get("participants", [])
			if parts.size() < 2:
				continue
			for i in range(parts.size() - 1):
				var a_id := str(parts[i])
				var b_id := str(parts[i + 1])
				if agent_nodes.has(a_id) and agent_nodes.has(b_id):
					var p0: Vector2 = agent_nodes[a_id].position + Vector2(0, -10)
					var p1: Vector2 = agent_nodes[b_id].position + Vector2(0, -10)
					path_overlay.draw_line(p0, p1, Color("#5E8068", 0.8), 2.2)

	if show_perception_overlay:
		var target_ids := [selected_agent_id] if selected_agent_id != "" else agent_nodes.keys()
		for aid in target_ids:
			if not agent_nodes.has(aid):
				continue
			var av: AgentVisual = agent_nodes[aid]
			if av.is_indoors:
				continue
			var rad_tiles := 8.0
			if latest_perceptions.has(aid):
				rad_tiles = float(latest_perceptions[aid].get("vision_radius", 8.0))
			path_overlay.draw_arc(av.position, rad_tiles * 32.0, 0, TAU, 36, Color("#5A768C", 0.35), 1.5)

func _center_camera() -> void:
	camera.position = IsoMath.world_to_screen(30.0, 30.0)
	camera.zoom = Vector2(0.85, 0.85)
	follow_agent_id = ""

func _process(delta: float) -> void:
	_anim_clock += delta
	if not is_paused and time_scale > 0.0:
		world_seconds += delta * time_scale

	for id in agent_nodes:
		var av: AgentVisual = agent_nodes[id]
		av.interpolate_at_world_time(world_seconds, delta, is_paused)

	if follow_agent_id != "" and agent_nodes.has(follow_agent_id):
		var target_av: AgentVisual = agent_nodes[follow_agent_id]
		camera.position = camera.position.lerp(target_av.position, minf(1.0, delta * 6.0))

	# Gentle tree sway
	for i in range(tree_nodes.size()):
		var tn: Node2D = tree_nodes[i]
		tn.rotation = sin(_anim_clock * 1.4 + float(i) * 0.5) * 0.025

	# Shimmer river gently
	if int(_anim_clock * 4.0) != int((_anim_clock - delta) * 4.0):
		terrain_layer.queue_redraw()
	if show_paths or show_interaction_lines or show_perception_overlay:
		path_overlay.queue_redraw()

	_update_day_night_lighting()
	ui.update_live_clock(world_seconds, time_scale, is_paused, current_weather, ws_client.connection_state)

func _update_day_night_lighting() -> void:
	var sec_of_day := fmod(world_seconds, 86400.0)
	var hour := sec_of_day / 3600.0
	var night_flag := hour >= 18.5 or hour < 5.5
	for bid in building_nodes:
		building_nodes[bid].set_night(night_flag)

	var target_col := Color(1.0, 1.0, 1.0, 1.0)
	if hour >= 5.0 and hour < 7.0: # Dawn
		var t := (hour - 5.0) / 2.0
		target_col = Color("#465961").lerp(Color("#F6E7D6"), t)
	elif hour >= 7.0 and hour < 16.5: # Day
		target_col = Color("#FFFFFF")
	elif hour >= 16.5 and hour < 19.0: # Dusk
		var t := (hour - 16.5) / 2.5
		target_col = Color("#FFFFFF").lerp(Color("#D8A88C"), t * 0.7).lerp(Color("#364B54"), t * 0.4)
	else: # Night
		target_col = Color("#455D66")

	if current_weather == "rain" or current_weather == "cloudy":
		target_col = target_col.lerp(Color("#8D9996"), 0.25)
	lighting_modulate.color = lighting_modulate.color.lerp(target_col, 0.08)

	# Morning mist & rain
	var mist_alpha := 0.0
	if hour >= 5.0 and hour < 8.5:
		mist_alpha = 0.22
	elif current_weather == "fog":
		mist_alpha = 0.35
	mist_rect.color.a = lerpf(mist_rect.color.a, mist_alpha, 0.05)
	rain_particles.emitting = (current_weather == "rain")

func _unhandled_input(event: InputEvent) -> void:
	if event is InputEventMouseButton:
		var mb := event as InputEventMouseButton
		if mb.button_index == MOUSE_BUTTON_WHEEL_UP and mb.pressed:
			camera.zoom = (camera.zoom * 1.1).clamp(Vector2(0.35, 0.35), Vector2(2.4, 2.4))
		elif mb.button_index == MOUSE_BUTTON_WHEEL_DOWN and mb.pressed:
			camera.zoom = (camera.zoom * 0.9).clamp(Vector2(0.35, 0.35), Vector2(2.4, 2.4))
		elif mb.button_index == MOUSE_BUTTON_LEFT:
			if mb.pressed:
				_dragging = true
				_drag_moved = false
				_last_mouse = mb.position
			else:
				_dragging = false
				if not _drag_moved:
					_handle_click(get_global_mouse_position(), mb.double_click)
	elif event is InputEventMouseMotion:
		var mm := event as InputEventMouseMotion
		if _dragging:
			var delta := mm.position - _last_mouse
			if delta.length() > 2.0:
				_drag_moved = true
				follow_agent_id = ""
			camera.position -= delta / camera.zoom
			_last_mouse = mm.position
		else:
			_handle_hover(get_global_mouse_position())
	elif event is InputEventMagnifyGesture:
		var mg := event as InputEventMagnifyGesture
		camera.zoom = (camera.zoom * mg.factor).clamp(Vector2(0.35, 0.35), Vector2(2.4, 2.4))
	elif event is InputEventPanGesture:
		var pg := event as InputEventPanGesture
		follow_agent_id = ""
		camera.position += pg.delta * 18.0 / camera.zoom
	elif event is InputEventKey and event.pressed and not event.echo:
		_handle_shortcut(event as InputEventKey)

func _handle_shortcut(ev: InputEventKey) -> void:
	match ev.keycode:
		KEY_SPACE:
			ws_client.post_control("/control/resume" if is_paused else "/control/pause")
		KEY_1:
			ws_client.post_control("/control/speed", {"time_scale": 1})
		KEY_2:
			ws_client.post_control("/control/speed", {"time_scale": 5})
		KEY_3:
			ws_client.post_control("/control/speed", {"time_scale": 10})
		KEY_4:
			ws_client.post_control("/control/speed", {"time_scale": 30})
		KEY_5:
			ws_client.post_control("/control/speed", {"time_scale": 60})
		KEY_6:
			ws_client.post_control("/control/speed", {"time_scale": 120})
		KEY_7:
			ws_client.post_control("/control/speed", {"time_scale": 240})
		KEY_8:
			ws_client.post_control("/control/speed", {"time_scale": 480})
		KEY_9:
			ws_client.post_control("/control/speed", {"time_scale": 960})
		KEY_F1:
			ui.toggle_debug()
		KEY_F2:
			show_all_names = not show_all_names
			for id in agent_nodes:
				agent_nodes[id].show_name_forced = show_all_names
				agent_nodes[id].queue_redraw()
		KEY_F3:
			show_paths = not show_paths
			path_overlay.queue_redraw()
		KEY_F4:
			ui.toggle_event_history()
		KEY_F5:
			ws_client.post_control("/control/snapshot")
			ui.show_toast("已请求保存世界快照")
		KEY_H:
			ui.toggle_all_ui()
		KEY_R:
			ui.toggle_relationship_graph(agent_nodes, latest_relationships)
		KEY_I:
			ui.toggle_interactions_list(latest_interactions)
		KEY_C:
			ui.toggle_commitments_list(latest_commitments)
		KEY_G:
			show_interaction_lines = not show_interaction_lines
			path_overlay.queue_redraw()
		KEY_V:
			show_perception_overlay = not show_perception_overlay
			path_overlay.queue_redraw()
		KEY_B:
			show_social_bubbles = not show_social_bubbles
			for id in agent_nodes:
				agent_nodes[id].show_social_bubbles = show_social_bubbles
				agent_nodes[id].queue_redraw()
		KEY_ESCAPE:
			follow_agent_id = ""
			_select_agent("")
			_select_building("")
			ui.close_inspectors()
		KEY_HOME:
			_center_camera()

func _handle_hover(world_mouse: Vector2) -> void:
	for id in agent_nodes:
		var av: AgentVisual = agent_nodes[id]
		var hit := (not av.is_indoors) and av.position.distance_to(world_mouse + Vector2(0, 12)) < 22.0
		if av.hovered != hit:
			av.hovered = hit
			av.queue_redraw()

func _handle_click(world_mouse: Vector2, is_double: bool) -> void:
	# Check agents first
	for id in agent_nodes:
		var av: AgentVisual = agent_nodes[id]
		if (not av.is_indoors) and av.position.distance_to(world_mouse + Vector2(0, 12)) < 24.0:
			_select_agent(id)
			if is_double:
				follow_agent_id = id
			return

	# Check buildings
	for bid in building_nodes:
		var bv: BuildingVisual = building_nodes[bid]
		if bv.position.distance_to(world_mouse) < 52.0:
			_select_building(bid)
			return

func _select_agent(id: String) -> void:
	selected_agent_id = id
	selected_building_id = ""
	for aid in agent_nodes:
		agent_nodes[aid].selected = (aid == id)
		agent_nodes[aid].queue_redraw()
	for bid in building_nodes:
		building_nodes[bid].selected = false
		building_nodes[bid].queue_redraw()
	if id != "" and agent_nodes.has(id):
		ui.show_agent_inspector(agent_nodes[id].agent_data)

func _select_building(bid: String) -> void:
	selected_building_id = bid
	selected_agent_id = ""
	for aid in agent_nodes:
		agent_nodes[aid].selected = false
		agent_nodes[aid].queue_redraw()
	for k in building_nodes:
		building_nodes[k].selected = (k == bid)
		building_nodes[k].queue_redraw()
	if bid != "" and building_nodes.has(bid):
		var indoor_list: Array = []
		for aid in agent_nodes:
			var av: AgentVisual = agent_nodes[aid]
			if av.is_indoors and av.building_id == bid:
				indoor_list.append(av.agent_data)
		ui.show_building_inspector(building_nodes[bid].building_data, indoor_list)

func focus_on_point(wx: float, wy: float) -> void:
	follow_agent_id = ""
	camera.position = IsoMath.world_to_screen(wx, wy)

func follow_agent(id: String) -> void:
	follow_agent_id = id

func select_and_focus_agent(id: String) -> void:
	if not agent_nodes.has(id):
		return
	var av: AgentVisual = agent_nodes[id]
	var ag: Dictionary = av.agent_data
	_select_agent(id)
	if bool(ag.get("indoors", false)):
		var bid := str(ag.get("building_id", ""))
		if building_nodes.has(bid):
			var bv: BuildingVisual = building_nodes[bid]
			var bdata: Dictionary = bv.building_data
			var pos: Dictionary = bdata.get("position", {})
			focus_on_point(float(pos.get("x", ag.get("x", 0))) + 1.0, float(pos.get("y", ag.get("y", 0))) + 1.0)
			return
	focus_on_point(float(ag.get("x", 0)), float(ag.get("y", 0)))

# WebSocket signal handlers
func _on_ws_connected() -> void:
	ui.set_connection_banner("")

func _on_ws_disconnected(reason: String) -> void:
	ui.set_connection_banner(reason)

func _on_snapshot(snap: Dictionary) -> void:
	_latest_snapshot = snap
	world_seconds = float(snap.get("world_seconds", world_seconds))
	time_scale = float(snap.get("time_scale", time_scale))
	is_paused = bool(snap.get("paused", is_paused))
	current_weather = str(snap.get("weather", current_weather))
	current_day = int(snap.get("day", current_day))
	current_season = str(snap.get("season", current_season))

	var agents: Array = snap.get("agents", [])
	var active_ids: Dictionary = {}
	for ag in agents:
		var id := str(ag.get("id", ""))
		if id == "":
			continue
		active_ids[id] = true
		if not agent_nodes.has(id):
			var av := AgentVisual.new()
			entities_layer.add_child(av)
			agent_nodes[id] = av
		agent_nodes[id].update_from_snapshot(ag)
		var home_id := str(ag.get("home_id", ""))
		var ag_name := str(ag.get("name", ""))
		if home_id != "" and ag_name != "" and building_nodes.has(home_id):
			building_nodes[home_id].building_data["name"] = ag_name + "宅"
			building_nodes[home_id].queue_redraw()
	for old_id in agent_nodes.keys():
		if not active_ids.has(old_id):
			agent_nodes[old_id].queue_free()
			agent_nodes.erase(old_id)

	var events: Array = snap.get("recent_events", [])
	ui.set_events(events)
	latest_relationships = snap.get("relationships", [])
	latest_interactions = snap.get("interactions", [])
	latest_commitments = snap.get("commitments", [])
	var percs = snap.get("perceptions", {})
	if typeof(percs) == TYPE_DICTIONARY:
		latest_perceptions = percs
	ui.update_social_data(agents, latest_relationships)

func _on_time_sync(payload: Dictionary, wt: int) -> void:
	world_seconds = float(wt)
	time_scale = float(payload.get("time_scale", time_scale))
	is_paused = bool(payload.get("paused", is_paused))
	current_weather = str(payload.get("weather", current_weather))
	current_day = int(payload.get("day", current_day))
	current_season = str(payload.get("season", current_season))

func _on_agents_sync(agents: Array, _wt: int) -> void:
	for ag in agents:
		var id := str(ag.get("id", ""))
		if id != "" and agent_nodes.has(id):
			agent_nodes[id].update_from_snapshot(ag)
		var home_id := str(ag.get("home_id", ""))
		var ag_name := str(ag.get("name", ""))
		if home_id != "" and ag_name != "" and building_nodes.has(home_id):
			building_nodes[home_id].building_data["name"] = ag_name + "宅"
			building_nodes[home_id].queue_redraw()
	if selected_agent_id != "" and agent_nodes.has(selected_agent_id):
		ui.show_agent_inspector(agent_nodes[selected_agent_id].agent_data)

func _on_action_updated(msg_type: String, payload: Dictionary, _wt: int) -> void:
	var aid := str(payload.get("agent_id", ""))
	if aid != "" and agent_nodes.has(aid):
		if msg_type == "ACTION_START":
			agent_nodes[aid].apply_action(payload)
		elif msg_type == "ACTION_COMPLETE" or msg_type == "ACTION_CANCEL":
			agent_nodes[aid].path_points.clear()
			agent_nodes[aid].current_action_type = "Idle"

func _on_event_received(ev: Dictionary) -> void:
	ui.push_event(ev)

func _on_weather_changed(w: String) -> void:
	current_weather = w

func _on_speed_pause_changed(msg_type: String, payload: Dictionary) -> void:
	if msg_type == "WORLD_PAUSED":
		is_paused = true
	elif msg_type == "WORLD_RESUMED":
		is_paused = false
	elif msg_type == "WORLD_SPEED_CHANGED":
		time_scale = float(payload.get("time_scale", time_scale))
		is_paused = bool(payload.get("paused", is_paused))

func _on_interaction_event(msg_type: String, payload: Dictionary) -> void:
	var iid := str(payload.get("id", ""))
	if iid == "":
		return
	var found := false
	for i in range(latest_interactions.size()):
		if str(latest_interactions[i].get("id", "")) == iid:
			if msg_type == "INTERACTION_COMPLETED" or msg_type == "INTERACTION_CANCELLED" or msg_type == "INTERACTION_REJECTED":
				latest_interactions.remove_at(i)
			else:
				latest_interactions[i] = payload
			found = true
			break
	if not found and msg_type != "INTERACTION_COMPLETED" and msg_type != "INTERACTION_CANCELLED" and msg_type != "INTERACTION_REJECTED":
		latest_interactions.append(payload)

func _on_relationship_updated(delta: Dictionary) -> void:
	var src := str(delta.get("source_id", ""))
	var dst := str(delta.get("target_id", ""))
	var dim := str(delta.get("dimension", ""))
	var nv := float(delta.get("new_value", 0.0))
	for i in range(latest_relationships.size()):
		var r: Dictionary = latest_relationships[i]
		if str(r.get("source_id", "")) == src and str(r.get("target_id", "")) == dst:
			r[dim] = nv
			break

func _on_commitment_updated(cmt: Dictionary) -> void:
	var cid := str(cmt.get("commitment_id", ""))
	for i in range(latest_commitments.size()):
		if str(latest_commitments[i].get("commitment_id", "")) == cid:
			latest_commitments[i] = cmt
			return
	latest_commitments.append(cmt)

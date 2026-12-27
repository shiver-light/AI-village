class_name RelationshipGraphPanel
extends PanelContainer

signal pair_selected(source_id: String, target_id: String)
signal agent_selected(agent_id: String)

var agents_by_id: Dictionary = {}
var relationships: Array = []

var node_pos: Dictionary = {}
var node_vel: Dictionary = {}
var dragging_id: String = ""
var selected_id: String = ""
var layer_mode: String = "overall" # overall, affection, trust, respect, attraction, dependence, jealousy, fear, guilt, familiarity, interest
var hide_weak: bool = true
var pan_offset: Vector2 = Vector2.ZERO
var graph_zoom: float = 1.0
var _panning: bool = false
var _last_mouse: Vector2 = Vector2.ZERO
var _settled: bool = false
var _font: Font

var _canvas: Control
var _layer_opt: OptionButton
var _weak_chk: CheckBox
var _detail_panel: PanelContainer
var _detail_title: Label
var _detail_body: RichTextLabel
var _curve_ctrl: Control
var _curve_points: Array = []
var _pair_src: String = ""
var _pair_dst: String = ""
var _pair_req_seq: int = 0
var _refresh_timer: Timer
var _ws: WorldWSClient = null

func set_ws_client(ws: WorldWSClient) -> void:
	_ws = ws

func _ready() -> void:
	_font = ThemeDB.fallback_font
	visible = false
	_build_ui()
	_refresh_timer = Timer.new()
	_refresh_timer.wait_time = 2.5
	_refresh_timer.autostart = true
	_refresh_timer.timeout.connect(_on_refresh_timer)
	add_child(_refresh_timer)

func _on_refresh_timer() -> void:
	if not visible:
		return
	if _detail_panel.visible and _pair_src != "" and _pair_dst != "":
		_fetch_pair_v2(_pair_src, _pair_dst)

func _build_ui() -> void:
	var vbox := VBoxContainer.new()
	vbox.set_anchors_preset(Control.PRESET_FULL_RECT)
	add_child(vbox)

	# Toolbar
	var bar := HBoxContainer.new()
	bar.add_theme_constant_override("separation", 10)
	vbox.add_child(bar)

	var title := Label.new()
	title.text = "山间社会关系图谱 V2 (R 关闭)"
	title.add_theme_color_override("font_color", Color("#343D35"))
	bar.add_child(title)

	_layer_opt = OptionButton.new()
	var layers := [
		["overall", "综合关系"], ["affection", "好感"], ["trust", "信任"],
		["respect", "尊重"], ["attraction", "爱慕/吸引"], ["dependence", "依赖"],
		["jealousy", "嫉妒"], ["fear", "恐惧"], ["guilt", "愧疚"],
		["familiarity", "熟悉"], ["interest", "利益"],
		["sexual_attr", "性吸引"], ["romantic_attr", "浪漫吸引"],
		["intimacy", "亲密关系"], ["psychsexual", "Psychosexual"]
	]
	for i in range(layers.size()):
		_layer_opt.add_item(layers[i][1], i)
		_layer_opt.set_item_metadata(i, layers[i][0])
	_layer_opt.item_selected.connect(func(idx: int):
		layer_mode = str(_layer_opt.get_item_metadata(idx))
		_canvas.queue_redraw()
	)
	bar.add_child(_layer_opt)

	_weak_chk = CheckBox.new()
	_weak_chk.text = "隐藏弱关系"
	_weak_chk.button_pressed = true
	_weak_chk.add_theme_color_override("font_color", Color("#343D35"))
	_weak_chk.toggled.connect(func(v: bool):
		hide_weak = v
		_canvas.queue_redraw()
	)
	bar.add_child(_weak_chk)

	var reset_btn := Button.new()
	reset_btn.text = "显示全部"
	reset_btn.pressed.connect(func():
		selected_id = ""
		pan_offset = Vector2.ZERO
		graph_zoom = 1.0
		_canvas.queue_redraw()
	)
	bar.add_child(reset_btn)

	var close_btn := Button.new()
	close_btn.text = "关闭"
	close_btn.pressed.connect(func(): visible = false)
	bar.add_child(close_btn)

	# Split: Canvas + Pair Detail
	var hbox := HBoxContainer.new()
	hbox.size_flags_vertical = Control.SIZE_EXPAND_FILL
	vbox.add_child(hbox)

	_canvas = Control.new()
	_canvas.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	_canvas.size_flags_vertical = Control.SIZE_EXPAND_FILL
	_canvas.clip_contents = true
	_canvas.draw.connect(_draw_graph)
	_canvas.gui_input.connect(_on_canvas_input)
	hbox.add_child(_canvas)

	_detail_panel = PanelContainer.new()
	_detail_panel.custom_minimum_size = Vector2(340, 0)
	_detail_panel.visible = false
	hbox.add_child(_detail_panel)

	var dv := VBoxContainer.new()
	_detail_panel.add_child(dv)
	_detail_title = Label.new()
	_detail_title.add_theme_color_override("font_color", Color("#343D35"))
	dv.add_child(_detail_title)

	_detail_body = RichTextLabel.new()
	_detail_body.size_flags_vertical = Control.SIZE_EXPAND_FILL
	_detail_body.add_theme_color_override("default_color", Color("#343D35"))
	dv.add_child(_detail_body)

	_curve_ctrl = Control.new()
	_curve_ctrl.custom_minimum_size = Vector2(320, 110)
	_curve_ctrl.draw.connect(_draw_curve)
	dv.add_child(_curve_ctrl)

func update_data(agents: Array, rels: Array) -> void:
	for ag in agents:
		var id := str(ag.get("id", ""))
		if id != "":
			agents_by_id[id] = ag
			if not node_pos.has(id):
				var idx := node_pos.size()
				var ang := float(idx) * TAU / 12.0
				node_pos[id] = Vector2(cos(ang) * 200.0, sin(ang) * 200.0)
				node_vel[id] = Vector2.ZERO
	relationships = rels
	_settled = false
	if visible:
		_canvas.queue_redraw()

func _process(delta: float) -> void:
	if not visible or _settled or node_pos.size() < 2:
		return
	var ids := node_pos.keys()
	var total_ke := 0.0
	for a in ids:
		if a == dragging_id:
			continue
		var pos_a: Vector2 = node_pos[a]
		var force: Vector2 = -pos_a * 0.45 # gentle center pull
		for b in ids:
			if a == b:
				continue
			var pos_b: Vector2 = node_pos[b]
			var diff: Vector2 = pos_a - pos_b
			var d := maxf(25.0, diff.length())
			force += diff.normalized() * (14000.0 / (d * d))
		var vel: Vector2 = (node_vel[a] + force * delta) * 0.84
		node_vel[a] = vel
		node_pos[a] = pos_a + vel * delta
		total_ke += vel.length_squared()
	if total_ke < 1.5:
		_settled = true
	_canvas.queue_redraw()

func _to_screen(p: Vector2) -> Vector2:
	return _canvas.size * 0.5 + pan_offset + p * graph_zoom

func _to_graph(s: Vector2) -> Vector2:
	return (s - _canvas.size * 0.5 - pan_offset) / graph_zoom

func _draw_graph() -> void:
	var center := _canvas.size * 0.5
	# Edges
	for r in relationships:
		if int(r.get("first_met_at", 0)) == 0:
			continue
		var src := str(r.get("source_id", ""))
		var dst := str(r.get("target_id", ""))
		if not node_pos.has(src) or not node_pos.has(dst):
			continue
		if selected_id != "" and src != selected_id and dst != selected_id:
			continue
		var val := _edge_value(r)
		if hide_weak and absf(val) < 8.0:
			continue

		var p0 := _to_screen(node_pos[src])
		var p1 := _to_screen(node_pos[dst])
		var dir := (p1 - p0).normalized()
		var perp := Vector2(-dir.y, dir.x) * 5.0
		var a := p0 + dir * 20.0 + perp
		var b := p1 - dir * 20.0 + perp
		var col := _edge_color(r, val)
		var width := clampf(absf(val) / 22.0, 1.0, 4.0)
		_canvas.draw_line(a, b, col, width)
		# Direction arrowhead
		var arrow_l := b - dir * 8.0 + perp * 0.8
		var arrow_r := b - dir * 8.0 - perp * 0.8
		_canvas.draw_line(b, arrow_l, col, width)
		_canvas.draw_line(b, arrow_r, col, width)

	# Nodes
	for id in node_pos:
		var sp := _to_screen(node_pos[id])
		var ag: Dictionary = agents_by_id.get(id, {})
		var app: Dictionary = ag.get("appearance", {})
		var col := Color(str(app.get("clothing_color", "#6E7F6B")))
		var rad := 18.0 if id != selected_id else 22.0
		_canvas.draw_circle(sp, rad, col)
		_canvas.draw_arc(sp, rad, 0, TAU, 24, Color("#343D35", 0.85), 1.6)
		var nm := str(ag.get("name", id))
		_canvas.draw_string(_font, sp + Vector2(-14, rad + 15), nm, HORIZONTAL_ALIGNMENT_LEFT, -1, 13, Color("#343D35"))

	# Legend
	_canvas.draw_string(_font, Vector2(12, 22), "图例：绿=正向  蓝=信任  粉=爱慕  黄=嫉妒  红=敌意  褐=利益", HORIZONTAL_ALIGNMENT_LEFT, -1, 12, Color("#343D35", 0.85))
	if center.x < 0:
		pass

func _edge_value(r: Dictionary) -> float:
	if layer_mode == "overall":
		return float(r.get("affection", 0)) * 0.45 + float(r.get("trust", 0)) * 0.35 + float(r.get("familiarity", 0)) * 0.25
	if layer_mode == "sexual_attr":
		return float(r.get("attraction", 0)) * 0.8 + float(r.get("dependence", 0)) * 0.2
	if layer_mode == "romantic_attr":
		return float(r.get("attraction", 0)) * 0.7 + float(r.get("affection", 0)) * 0.3
	if layer_mode == "intimacy":
		return float(r.get("trust", 0)) * 0.5 + float(r.get("familiarity", 0)) * 0.5
	if layer_mode == "psychsexual":
		return float(r.get("attraction", 0)) * 0.6 + float(r.get("trust", 0)) * 0.4
	return float(r.get(layer_mode, 0))

func _edge_color(r: Dictionary, val: float) -> Color:
	var alpha := clampf(0.30 + absf(val) / 100.0, 0.25, 0.90)
	match layer_mode:
		"trust": return Color("#5A768C", alpha)
		"attraction", "romantic_attr": return Color("#B07B84", alpha)
		"sexual_attr", "psychsexual": return Color("#9E5B78", alpha)
		"intimacy": return Color("#4F8A7B", alpha)
		"jealousy": return Color("#B09352", alpha)
		"interest": return Color("#8B6F4E", alpha)
		_:
			if val < -15.0:
				return Color("#9B514B", alpha)
			return Color("#5E8068", alpha)

func _on_canvas_input(ev: InputEvent) -> void:
	if ev is InputEventMouseButton:
		var mb := ev as InputEventMouseButton
		if mb.button_index == MOUSE_BUTTON_WHEEL_UP and mb.pressed:
			graph_zoom = clampf(graph_zoom * 1.1, 0.4, 2.2)
			_canvas.queue_redraw()
		elif mb.button_index == MOUSE_BUTTON_WHEEL_DOWN and mb.pressed:
			graph_zoom = clampf(graph_zoom * 0.9, 0.4, 2.2)
			_canvas.queue_redraw()
		elif mb.button_index == MOUSE_BUTTON_LEFT:
			if mb.pressed:
				_last_mouse = mb.position
				# Hit test nodes
				for id in node_pos:
					if _to_screen(node_pos[id]).distance_to(mb.position) < 22.0:
						dragging_id = id
						selected_id = id
						emit_signal("agent_selected", id)
						_canvas.queue_redraw()
						return
				# Hit test edges
				var hit_edge := _hit_test_edge(mb.position)
				if not hit_edge.is_empty():
					show_pair_detail(str(hit_edge["source_id"]), str(hit_edge["target_id"]))
					return
				_panning = true
			else:
				dragging_id = ""
				_panning = false
	elif ev is InputEventMouseMotion:
		var mm := ev as InputEventMouseMotion
		if dragging_id != "":
			node_pos[dragging_id] = _to_graph(mm.position)
			node_vel[dragging_id] = Vector2.ZERO
			_canvas.queue_redraw()
		elif _panning:
			pan_offset += mm.position - _last_mouse
			_last_mouse = mm.position
			_canvas.queue_redraw()

func _hit_test_edge(pos: Vector2) -> Dictionary:
	for r in relationships:
		if int(r.get("first_met_at", 0)) == 0:
			continue
		var src := str(r.get("source_id", ""))
		var dst := str(r.get("target_id", ""))
		if not node_pos.has(src) or not node_pos.has(dst):
			continue
		var val := _edge_value(r)
		if hide_weak and absf(val) < 8.0:
			continue
		var p0 := _to_screen(node_pos[src])
		var p1 := _to_screen(node_pos[dst])
		var closest := Geometry2D.get_closest_point_to_segment(pos, p0, p1)
		if closest.distance_to(pos) < 8.0:
			return r
	return {}

func show_pair_detail(src: String, dst: String) -> void:
	_pair_src = src
	_pair_dst = dst
	_detail_panel.visible = true
	var ag_a: Dictionary = agents_by_id.get(src, {})
	var ag_b: Dictionary = agents_by_id.get(dst, {})
	var name_a := str(ag_a.get("name", src))
	var name_b := str(ag_b.get("name", dst))
	_detail_title.text = "%s × %s" % [name_a, name_b]

	var r_ab := _find_rel(src, dst)
	var r_ba := _find_rel(dst, src)
	var base_txt := _format_base_pair_text(name_a, name_b, r_ab, r_ba)
	_detail_body.text = base_txt + "\n\n加载 V2 深度关系数据..."
	emit_signal("pair_selected", src, dst)
	_fetch_pair_v2(src, dst)

func _format_base_pair_text(name_a: String, name_b: String, r_ab: Dictionary, r_ba: Dictionary) -> String:
	var labels_ab := ", ".join(r_ab.get("labels", []))
	var labels_ba := ", ".join(r_ba.get("labels", []))
	return (
		"互动次数：%d   |   标签：%s\n" % [int(r_ab.get("interaction_count", 0)), labels_ab] +
		"双向对比 (%s→%s / %s→%s)：\n" % [name_a, name_b, name_b, name_a] +
		"  好感：%.1f / %.1f   信任：%.1f / %.1f\n" % [float(r_ab.get("affection", 0)), float(r_ba.get("affection", 0)), float(r_ab.get("trust", 0)), float(r_ba.get("trust", 0))] +
		"  尊重：%.1f / %.1f   爱慕：%.1f / %.1f\n" % [float(r_ab.get("respect", 0)), float(r_ba.get("respect", 0)), float(r_ab.get("attraction", 0)), float(r_ba.get("attraction", 0))] +
		"  依赖：%.1f / %.1f   熟悉：%.1f / %.1f\n" % [float(r_ab.get("dependence", 0)), float(r_ba.get("dependence", 0)), float(r_ab.get("familiarity", 0)), float(r_ba.get("familiarity", 0))] +
		"  嫉妒：%.1f / %.1f   恐惧：%.1f / %.1f   愧疚：%.1f / %.1f\n" % [float(r_ab.get("jealousy", 0)), float(r_ba.get("jealousy", 0)), float(r_ab.get("fear", 0)), float(r_ba.get("fear", 0)), float(r_ab.get("guilt", 0)), float(r_ba.get("guilt", 0))] +
		"%s印象：%s\n" % [name_a, str(r_ab.get("subjective_impression", "暂无"))] +
		"%s印象：%s | 对方标签：%s" % [name_b, str(r_ba.get("subjective_impression", "暂无")), labels_ba]
	)

func _fetch_pair_v2(src: String, dst: String) -> void:
	var ws: WorldWSClient = _ws
	if ws == null:
		ws = get_node_or_null("/root/Main/World/WSClient")
	if ws == null or not ws.has_method("fetch_json"):
		return
	_pair_req_seq += 1
	var req_seq := _pair_req_seq
	ws.fetch_json("/relationships/%s/%s" % [src, dst], func(data):
		if _pair_req_seq != req_seq or _pair_src != src or _pair_dst != dst or typeof(data) != TYPE_DICTIONARY:
			return
		var ag_a: Dictionary = agents_by_id.get(src, {})
		var ag_b: Dictionary = agents_by_id.get(dst, {})
		var name_a := str(ag_a.get("name", src))
		var name_b := str(ag_b.get("name", dst))
		var r_ab: Dictionary = data.get("forward", {}) if typeof(data.get("forward")) == TYPE_DICTIONARY else {}
		var r_ba: Dictionary = data.get("reverse", {}) if typeof(data.get("reverse")) == TYPE_DICTIONARY else {}
		var lines := PackedStringArray([_format_base_pair_text(name_a, name_b, r_ab, r_ba)])

		var is_partner := bool(data.get("partner_confirmed", false))
		lines.append("\n【Partner 状态】: %s" % ("已确认伴侣" if is_partner else "无伴侣关系"))

		var attr: Dictionary = data.get("attraction", {}) if typeof(data.get("attraction")) == TYPE_DICTIONARY else {}
		var at_f = attr.get("forward", null)
		var at_r = attr.get("reverse", null)
		if typeof(at_f) == TYPE_DICTIONARY or typeof(at_r) == TYPE_DICTIONARY:
			var sf := float(at_f.get("sexual", 0)) if typeof(at_f) == TYPE_DICTIONARY else 0.0
			var sr := float(at_r.get("sexual", 0)) if typeof(at_r) == TYPE_DICTIONARY else 0.0
			var rf := float(at_f.get("romantic", 0)) if typeof(at_f) == TYPE_DICTIONARY else 0.0
			var rr := float(at_r.get("romantic", 0)) if typeof(at_r) == TYPE_DICTIONARY else 0.0
			lines.append("【吸引模型】 性吸引 %.2f/%.2f | 浪漫吸引 %.2f/%.2f" % [sf, sr, rf, rr])

		var ps: Dictionary = data.get("psychsexual", {}) if typeof(data.get("psychsexual")) == TYPE_DICTIONARY else {}
		var ps_s = ps.get("source", null)
		var ps_t = ps.get("target", null)
		if typeof(ps_s) == TYPE_DICTIONARY or typeof(ps_t) == TYPE_DICTIONARY:
			var st1 := int(ps_s.get("stage", 0)) if typeof(ps_s) == TYPE_DICTIONARY else 0
			var st2 := int(ps_t.get("stage", 0)) if typeof(ps_t) == TYPE_DICTIONARY else 0
			var sm1 := str(ps_s.get("shame_mode", "Normal")) if typeof(ps_s) == TYPE_DICTIONARY else "Normal"
			var sm2 := str(ps_t.get("shame_mode", "Normal")) if typeof(ps_t) == TYPE_DICTIONARY else "Normal"
			lines.append("【Psychosexual】 %s(S%d/%s) | %s(S%d/%s)" % [name_a, st1, sm1, name_b, st2, sm2])

		var lv = data.get("living", null)
		if typeof(lv) == TYPE_DICTIONARY and not lv.is_empty():
			lines.append("【居住安排】 模式=%s | 居所=%s | 预期落差=%.2f" % [
				str(lv.get("mode", "independent")), str(lv.get("shared_home_id", "各自独立")), float(lv.get("expectation_gap", 0))
			])

		var ints: Array = data.get("interactions", []) if typeof(data.get("interactions")) == TYPE_ARRAY else []
		lines.append("\n【近期双人互动 (%d)】" % ints.size())
		for i in range(mini(5, ints.size())):
			var in_obj: Dictionary = ints[i]
			lines.append("  • %s [%s] @ %s" % [str(in_obj.get("type", "")), str(in_obj.get("state", "")), str(in_obj.get("location_name", ""))])

		var cevs: Array = data.get("causal_events", []) if typeof(data.get("causal_events")) == TYPE_ARRAY else []
		lines.append("\n【关键因果事件 (%d)】" % cevs.size())
		for i in range(maxi(0, cevs.size() - 5), cevs.size()):
			var cev: Dictionary = cevs[i]
			lines.append("  • [%s] %s" % [str(cev.get("event_type", "")), str(cev.get("summary", ""))])

		if data.has("deltas") and typeof(data.get("deltas")) == TYPE_ARRAY:
			set_history_curve(data.get("deltas", []))

		_detail_body.text = "\n".join(lines)
	)

func set_history_curve(deltas: Array) -> void:
	_curve_points = deltas
	_curve_ctrl.queue_redraw()

func _draw_curve() -> void:
	var w := _curve_ctrl.size.x
	var h := _curve_ctrl.size.y
	_curve_ctrl.draw_rect(Rect2(0, 0, w, h), Color("#EAE4D6"))
	_curve_ctrl.draw_line(Vector2(0, h * 0.5), Vector2(w, h * 0.5), Color("#343D35", 0.25), 1.0)
	if _curve_points.size() < 2:
		_curve_ctrl.draw_string(_font, Vector2(10, h * 0.5), "暂无历史变化曲线", HORIZONTAL_ALIGNMENT_LEFT, -1, 12, Color("#343D35", 0.7))
		return
	var pts := PackedVector2Array()
	var n := mini(_curve_points.size(), 40)
	var start := _curve_points.size() - n
	for i in range(n):
		var d: Dictionary = _curve_points[start + i]
		var x := (float(i) / maxf(1.0, float(n - 1))) * (w - 16.0) + 8.0
		var v := clampf(float(d.get("new_value", 0.0)), -100.0, 100.0)
		var y := h * 0.5 - (v / 100.0) * (h * 0.42)
		pts.append(Vector2(x, y))
	_curve_ctrl.draw_polyline(pts, Color("#5E8068"), 2.0)

func _find_rel(src: String, dst: String) -> Dictionary:
	for r in relationships:
		if str(r.get("source_id", "")) == src and str(r.get("target_id", "")) == dst:
			return r
	return {}

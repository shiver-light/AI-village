class_name UIController
extends CanvasLayer

@onready var root_control: Control = $Root
@onready var hud_label: Label = $Root/TopBar/HBox/WorldInfoLabel
@onready var pause_btn: Button = $Root/TopBar/HBox/PauseBtn
@onready var speed_label: Label = $Root/TopBar/HBox/SpeedLabel
@onready var banner_label: Label = $Root/ConnBanner
@onready var event_feed_list: VBoxContainer = $Root/EventFeed/VBox
@onready var history_panel: PanelContainer = $Root/HistoryPanel
@onready var history_list: RichTextLabel = $Root/HistoryPanel/VBox/HistoryText
@onready var inspector_panel: PanelContainer = $Root/InspectorPanel
@onready var inspector_title: Label = $Root/InspectorPanel/VBox/Title
@onready var inspector_body: RichTextLabel = $Root/InspectorPanel/VBox/Body
@onready var follow_btn: Button = $Root/InspectorPanel/VBox/FollowBtn
@onready var debug_panel: PanelContainer = $Root/DebugPanel
@onready var debug_text: Label = $Root/DebugPanel/DebugText
@onready var rel_graph: RelationshipGraphPanel = $Root/RelationshipGraph
@onready var inner_world_panel: InnerWorldPanel = $Root/InnerWorldPanel
@onready var inner_world_btn: Button = $Root/InspectorPanel/VBox/InnerWorldBtn

var _world: Node = null
var _events: Array = []
var _social_events: Array[Dictionary] = []
var _social_only := false
var _current_agent_id: String = ""
var _last_metrics_poll: float = 0.0
var _server_metrics: Dictionary = {}
var _roster_panel: PanelContainer = null
var _roster_list: VBoxContainer = null
var _inner_world_req_seq: int = 0

func _ready() -> void:
	_world = get_parent()
	var filter := CheckButton.new()
	filter.text = "只看约会、恋爱和冲突"
	var box := history_list.get_parent()
	box.add_child(filter)
	box.move_child(filter, history_list.get_index())
	filter.toggled.connect(func(enabled: bool):
		_social_only = enabled
		_refresh_event_feed()
	)
	history_panel.visible = false
	inspector_panel.visible = false
	debug_panel.visible = false
	banner_label.visible = false

	pause_btn.pressed.connect(func():
		var ws: WorldWSClient = _world.get_node("WSClient")
		ws.post_control("/control/resume" if _world.is_paused else "/control/pause")
	)
	_setup_resident_roster()
	follow_btn.pressed.connect(func():
		if _current_agent_id != "":
			_world.follow_agent(_current_agent_id)
	)
	inner_world_btn.pressed.connect(func():
		_open_inner_world_for_current_agent()
	)
	inner_world_panel.closed.connect(func():
		_inner_world_req_seq += 1
	)
	rel_graph.pair_selected.connect(func(src: String, dst: String):
		var ws: WorldWSClient = _world.get_node("WSClient")
		ws.fetch_json("/relationships/%s/%s/history" % [src, dst], func(data):
			if typeof(data) == TYPE_DICTIONARY:
				rel_graph.set_history_curve(data.get("deltas", []))
		)
	)

func _open_inner_world_for_current_agent() -> void:
	if _current_agent_id == "":
		return
	_inner_world_req_seq += 1
	var req_seq := _inner_world_req_seq
	var target_id := _current_agent_id
	var ws: WorldWSClient = _world.get_node("WSClient")
	var ag_name := target_id
	if _world.agent_nodes.has(target_id):
		ag_name = str(_world.agent_nodes[target_id].agent_data.get("name", target_id))
	ws.fetch_json("/agents/%s/psychology" % target_id, func(pdata):
		if _current_agent_id != target_id or _inner_world_req_seq != req_seq:
			return
		if typeof(pdata) == TYPE_DICTIONARY:
			ws.fetch_json("/agents/%s/attractions" % target_id, func(adata):
				var arr: Array = adata if typeof(adata) == TYPE_ARRAY else []
				ws.fetch_json("/agents/%s/metacognition" % target_id, func(mdata):
					var md: Dictionary = mdata if typeof(mdata) == TYPE_DICTIONARY else {}
					ws.fetch_json("/agents/%s/development" % target_id, func(ddata):
						var dd: Dictionary = ddata if typeof(ddata) == TYPE_DICTIONARY else {}
						ws.fetch_json("/agents/%s/relationship-cognition" % target_id, func(rcdata):
							var rcd: Dictionary = rcdata if typeof(rcdata) == TYPE_DICTIONARY else {}
							ws.fetch_json("/agents/%s/courtship" % target_id, func(cdata):
								var cd: Dictionary = cdata if typeof(cdata) == TYPE_DICTIONARY else {}
								ws.fetch_json("/agents/%s/intimacy" % target_id, func(idata):
									var idd: Dictionary = idata if typeof(idata) == TYPE_DICTIONARY else {}
									ws.fetch_json("/agents/%s/autonomy" % target_id, func(audata):
										var aud: Dictionary = audata if typeof(audata) == TYPE_DICTIONARY else {}
										ws.fetch_json("/agents/%s/network" % target_id, func(ndata):
											var nd: Dictionary = ndata if typeof(ndata) == TYPE_DICTIONARY else {}
											ws.fetch_json("/agents/%s/post-intimacy" % target_id, func(pidata):
												var pid: Dictionary = pidata if typeof(pidata) == TYPE_DICTIONARY else {}
												ws.fetch_json("/agents/%s/knowledge" % target_id, func(kdata):
													var kd: Dictionary = kdata if typeof(kdata) == TYPE_DICTIONARY else {}
													ws.fetch_json("/agents/%s/long-term" % target_id, func(ltdata):
														var ltd: Dictionary = ltdata if typeof(ltdata) == TYPE_DICTIONARY else {}
														ws.fetch_json("/agents/%s/relationship-conflicts" % target_id, func(cfdata):
															var cfd: Dictionary = cfdata if typeof(cfdata) == TYPE_DICTIONARY else {}
															ws.fetch_json("/agents/%s/mind-inspector" % target_id, func(mdata2):
																var mindd: Dictionary = mdata2 if typeof(mdata2) == TYPE_DICTIONARY else {}
																ws.fetch_json("/agents/%s/goals" % target_id, func(gdata):
																	var gd: Dictionary = gdata if typeof(gdata) == TYPE_DICTIONARY else {}
																	ws.fetch_json("/agents/%s/schedule" % target_id, func(sdata):
																		var sd: Dictionary = sdata if typeof(sdata) == TYPE_DICTIONARY else {}
																		ws.fetch_json("/agents/%s/groups" % target_id, func(grdata):
																			var grd: Dictionary = grdata if typeof(grdata) == TYPE_DICTIONARY else {}
																			ws.fetch_json("/agents/%s/psychsexual" % target_id, func(psdata):
																				if _current_agent_id != target_id or _inner_world_req_seq != req_seq:
																					return
																				var psd: Dictionary = psdata if typeof(psdata) == TYPE_DICTIONARY else {}
																				inner_world_panel.set_psychsexual_data(psd)
																				inner_world_panel.show_for_agent(target_id, ag_name, pdata, arr, md, dd, rcd, cd, idd, aud, nd, pid, kd, ltd, cfd, mindd, gd, sd, grd)
																			)
																		)
																	)
																)
															)
														)
													)
												)
											)
										)
									)
								)
							)
						)
					)
				)
			)
	)

func update_live_clock(world_sec: float, scale: float, paused: bool, weather: String, ws_state: String) -> void:
	var day := int(world_sec / 86400.0) + 1
	var sod := int(world_sec) % 86400
	var h := sod / 3600
	var m := (sod % 3600) / 60
	var weather_cn := _weather_name(weather)
	var season_cn := _season_name(str(_world.current_season))

	hud_label.text = "DAY %03d  %02d:%02d  ·  %s  ·  %s" % [day, h, m, season_cn, weather_cn]
	speed_label.text = "暂停" if paused else ("%dx" % int(scale))
	pause_btn.text = "继续" if paused else "暂停"

	if debug_panel.visible:
		_last_metrics_poll += get_process_delta_time()
		if _last_metrics_poll >= 1.0:
			_last_metrics_poll = 0.0
			var ws: WorldWSClient = _world.get_node("WSClient")
			ws.fetch_json("/metrics", func(m):
				if typeof(m) == TYPE_DICTIONARY:
					_server_metrics = m
			)
		var act_cnt := 0
		for aid in _world.agent_nodes:
			if _world.agent_nodes[aid].current_action_type != "Idle":
				act_cnt += 1
		debug_text.text = (
			"FPS: %d  |  Day %d %02d:%02d (%dx)\n" % [Engine.get_frames_per_second(), day, h, m, int(scale)] +
			"Population: %d  |  Active Actions: %d\n" % [_world.agent_nodes.size(), act_cnt] +
			"Interacting: %d  |  Active Ints: %d\n" % [int(_server_metrics.get("interacting_agents", 0)), int(_server_metrics.get("active_interactions", 0))] +
			"Today Int/Meet/Rej: %d / %d / %d\n" % [int(_server_metrics.get("today_interactions", 0)), int(_server_metrics.get("today_first_meetings", 0)), int(_server_metrics.get("today_rejections", 0))] +
			"Today Pos/Neg/Cmt: %d / %d / %d\n" % [int(_server_metrics.get("today_positive_events", 0)), int(_server_metrics.get("today_negative_events", 0)), int(_server_metrics.get("today_commitments", 0))] +
			"Friends: %d (Mutual %d) | Isolated: %d\n" % [int(_server_metrics.get("friend_edges", 0)), int(_server_metrics.get("mutual_friend_pairs", 0)), int(_server_metrics.get("isolated_agents", 0))] +
			"Avg Fam/Trust/Density: %.1f / %.1f / %.3f\n" % [float(_server_metrics.get("avg_familiarity", 0)), float(_server_metrics.get("avg_trust", 0)), float(_server_metrics.get("network_density", 0))] +
			"Rel Changes: %d  |  WS: %s\n" % [int(_server_metrics.get("relationship_changes", 0)), ws_state] +
			"LLM: Disabled (Rule-based)"
		)

func set_connection_banner(msg: String) -> void:
	banner_label.visible = (msg != "")
	banner_label.text = msg

func show_toast(msg: String) -> void:
	banner_label.visible = true
	banner_label.text = msg
	get_tree().create_timer(2.0).timeout.connect(func():
		if banner_label.text == msg:
			banner_label.visible = false
	)

func _remember_social(ev: Dictionary) -> void:
	var payload = ev.get("payload")
	var etype := str(ev.get("event_type", ""))
	if etype != "ConflictStarted" and etype != "PsychSexualEvent" and not (payload is Dictionary and payload.has("courtship_stage")):
		return
	_social_events.append(ev)
	if _social_events.size() > 100:
		_social_events.pop_front()

func set_events(evs: Array) -> void:
	_social_events.clear()
	for ev in evs:
		_remember_social(ev)
	_events = evs.duplicate()
	_refresh_event_feed()

func push_event(ev: Dictionary) -> void:
	_events.append(ev)
	_remember_social(ev)
	if _events.size() > 200:
		_events.pop_front()
	_refresh_event_feed()

func _refresh_event_feed() -> void:
	for c in event_feed_list.get_children():
		c.queue_free()
	var start := maxi(0, _events.size() - 2)
	for i in range(start, _events.size()):
		var ev: Dictionary = _events[i]
		var wt := int(ev.get("world_time", 0))
		var sod := wt % 86400
		var btn := Button.new()
		btn.flat = true
		btn.alignment = HORIZONTAL_ALIGNMENT_LEFT
		btn.text = "%02d:%02d  %s" % [sod / 3600, (sod % 3600) / 60, str(ev.get("summary", ""))]
		btn.add_theme_color_override("font_color", Color("#343D35"))
		var loc: Dictionary = ev.get("location", {})
		btn.pressed.connect(func():
			if loc.has("x") and loc.has("y"):
				_world.focus_on_point(float(loc["x"]), float(loc["y"]))
		)
		event_feed_list.add_child(btn)

	if history_panel.visible:
		var lines := PackedStringArray()
		var history: Array = _social_events if _social_only else _events
		if _social_only and history.is_empty():
			lines.append("近期还没有约会、恋爱或冲突记录。")
		for i in range(history.size() - 1, -1, -1):
			var ev: Dictionary = history[i]
			var wt := int(ev.get("world_time", 0))
			var sod := wt % 86400
			lines.append("%02d:%02d  %s" % [sod / 3600, (sod % 3600) / 60, str(ev.get("summary", ""))])
		history_list.text = "\n".join(lines)

func show_agent_inspector(data: Dictionary) -> void:
	if data.is_empty():
		return
	var prev_agent_id := _current_agent_id
	_current_agent_id = str(data.get("id", ""))
	inspector_panel.visible = true
	follow_btn.visible = true
	inner_world_btn.visible = true
	inspector_title.text = "%s · %s (%d岁)" % [str(data.get("name", "")), str(data.get("occupation", "")), int(data.get("age", 0))]

	var n: Dictionary = data.get("needs", {})
	var act = data.get("current_action", null)
	var act_type := "空闲"
	var reason := "暂无"
	if typeof(act) == TYPE_DICTIONARY:
		act_type = str(act.get("type", "Idle"))
		reason = str(act.get("reason", ""))

	var status_loc := "室外 (%.1f, %.1f)" % [float(data.get("x", 0)), float(data.get("y", 0))]
	if bool(data.get("indoors", false)):
		status_loc = "室内 (%s)" % str(data.get("building_id", ""))

	var social_goal := str(data.get("social_goal", ""))
	var rel_lines := PackedStringArray()
	var my_rels: Array = []
	for r in _world.latest_relationships:
		if str(r.get("source_id", "")) == _current_agent_id and int(r.get("first_met_at", 0)) > 0:
			my_rels.append(r)
	my_rels.sort_custom(func(a, b): return float(a.get("affection", 0)) > float(b.get("affection", 0)))
	for i in range(mini(5, my_rels.size())):
		var r: Dictionary = my_rels[i]
		var tid := str(r.get("target_id", ""))
		var tname := tid
		if _world.agent_nodes.has(tid):
			tname = str(_world.agent_nodes[tid].agent_data.get("name", tid))
		rel_lines.append("  %s: 好感%.0f 信任%.0f 熟悉%.0f" % [tname, float(r.get("affection", 0)), float(r.get("trust", 0)), float(r.get("familiarity", 0))])
	var rel_summary := "\n".join(rel_lines) if rel_lines.size() > 0 else "  暂无熟识居民"

	var base_text := (
		"位置：%s\n" % status_loc +
		"当前行为：%s\n" % act_type +
		"决策原因：%s\n" % reason +
		"社交动机：%s\n\n" % (social_goal if social_goal != "" else "暂无") +
		"需求满足度：\n" +
		"  饱腹 %.0f%%   精力 %.0f%%\n" % [float(n.get("hunger", 0))*100, float(n.get("energy", 0))*100] +
		"  社交 %.0f%%   独处 %.0f%%\n" % [float(n.get("social", 0))*100, float(n.get("solitude", 0))*100] +
		"  舒适 %.0f%%   安全 %.0f%%\n" % [float(n.get("comfort", 0))*100, float(n.get("safety", 0))*100] +
		"  娱乐 %.0f%%   成就 %.0f%%\n\n" % [float(n.get("entertainment", 0))*100, float(n.get("achievement", 0))*100] +
		"主要社会关系 (按R看图谱)：\n%s" % rel_summary
	)
	inspector_body.text = base_text

	var target_id := _current_agent_id
	var ws: WorldWSClient = _world.get_node("WSClient")
	ws.fetch_json("/agents/%s/psychsexual" % target_id, func(ps):
		if _current_agent_id != target_id or typeof(ps) != TYPE_DICTIONARY:
			return
		if not ps.has("preset"):
			return
		var last_act := str(ps.get("last_action", ""))
		if last_act == "":
			last_act = "暂无"
		var last_conc := str(ps.get("last_concrete_id", ""))
		if last_conc != "":
			last_act = "%s (%s)" % [last_act, last_conc]
		var ps_block := (
			"\n\n心理演化与线索 (%s)：\n" % str(ps.get("preset", "")) +
			"  阶段：S%d | NTR S%d | Group S%d\n" % [int(ps.get("stage", 0)), int(ps.get("ntr_stage", 0)), int(ps.get("group_stage", 0))] +
			"  羞辱状态：%s | 依附度：%.0f%% | 习惯化：%.0f%%\n" % [str(ps.get("shame_mode", "Normal")), float(ps.get("dependence", 0))*100, float(ps.get("habituation", 0))*100] +
			"  抑制/防线：SIS1=%.2f  SIS2=%.2f  AlphaGap=%.2f\n" % [float(ps.get("curr_sis1", 0)), float(ps.get("curr_sis2", 0)), float(ps.get("curr_alpha_gap", 0))] +
			"  最近心理指令：%s" % last_act
		)
		inspector_body.text = base_text + ps_block
	)
	if inner_world_panel.visible and _current_agent_id != prev_agent_id:
		_open_inner_world_for_current_agent()

func _setup_resident_roster() -> void:
	var top_hbox := pause_btn.get_parent()
	for sp_val in [240, 480, 960]:
		var sp_btn := Button.new()
		sp_btn.text = "%dx" % sp_val
		sp_btn.tooltip_text = "切换倍速至 %dx" % sp_val
		var target_scale := float(sp_val)
		sp_btn.pressed.connect(func():
			var ws: WorldWSClient = _world.get_node("WSClient")
			ws.post_control("/control/speed", {"time_scale": target_scale})
		)
		top_hbox.add_child(sp_btn)

	var roster_btn := Button.new()
	roster_btn.text = "居民名录"
	roster_btn.tooltip_text = "查看全部居民（含室内），点击快速定位与查看心理线索"
	top_hbox.add_child(roster_btn)

	_roster_panel = PanelContainer.new()
	_roster_panel.visible = false
	_roster_panel.position = Vector2(16, 56)
	_roster_panel.custom_minimum_size = Vector2(230, 340)
	var vbox := VBoxContainer.new()
	var title := Label.new()
	title.text = "村落居民名录（点击定位）"
	vbox.add_child(title)
	var scroll := ScrollContainer.new()
	scroll.custom_minimum_size = Vector2(215, 300)
	scroll.size_flags_vertical = Control.SIZE_EXPAND_FILL
	_roster_list = VBoxContainer.new()
	_roster_list.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	scroll.add_child(_roster_list)
	vbox.add_child(scroll)
	_roster_panel.add_child(vbox)
	root_control.add_child(_roster_panel)

	roster_btn.pressed.connect(func():
		_roster_panel.visible = not _roster_panel.visible
		if _roster_panel.visible:
			_refresh_resident_roster()
	)

func _refresh_resident_roster() -> void:
	if _roster_list == null:
		return
	for c in _roster_list.get_children():
		c.queue_free()
	var ids: Array = _world.agent_nodes.keys()
	ids.sort()
	for aid in ids:
		var ag: Dictionary = _world.agent_nodes[aid].agent_data
		var nm := str(ag.get("name", aid))
		var loc_tag := "室外"
		if bool(ag.get("indoors", false)):
			loc_tag = "室内:" + str(ag.get("building_id", ""))
		var btn := Button.new()
		btn.alignment = HORIZONTAL_ALIGNMENT_LEFT
		btn.text = "%s [%s]" % [nm, loc_tag]
		var target_id := str(aid)
		btn.pressed.connect(func():
			_world.select_and_focus_agent(target_id)
		)
		_roster_list.add_child(btn)

func show_building_inspector(bdata: Dictionary, indoor_agents: Array) -> void:
	_current_agent_id = ""
	inspector_panel.visible = true
	follow_btn.visible = false
	inner_world_btn.visible = false
	inspector_title.text = "%s (%s)" % [str(bdata.get("name", "")), str(bdata.get("type", ""))]
	var names := PackedStringArray()
	for ag in indoor_agents:
		names.append("• " + str(ag.get("name", "")))
	var inside_str := "\n".join(names) if names.size() > 0 else "暂无"
	inspector_body.text = (
		"容纳人数：%d\n" % int(bdata.get("capacity", 0)) +
		"当前内部居民 (%d)：\n%s" % [indoor_agents.size(), inside_str]
	)

func close_inspectors() -> void:
	inspector_panel.visible = false
	history_panel.visible = false
	rel_graph.visible = false
	inner_world_panel.visible = false

func update_social_data(agents: Array, rels: Array) -> void:
	rel_graph.update_data(agents, rels)

func toggle_relationship_graph(agent_nodes: Dictionary, rels: Array) -> void:
	if not rel_graph.visible:
		var arr: Array = []
		for id in agent_nodes:
			arr.append(agent_nodes[id].agent_data)
		rel_graph.update_data(arr, rels)
	rel_graph.visible = not rel_graph.visible

func toggle_interactions_list(ints: Array) -> void:
	inspector_panel.visible = true
	follow_btn.visible = false
	inspector_title.text = "当前进行中的交互 (%d)" % ints.size()
	var lines := PackedStringArray()
	for in_obj in ints:
		lines.append("• %s [%s] @ %s (%s)" % [
			str(in_obj.get("type", "")),
			str(in_obj.get("state", "")),
			str(in_obj.get("location_name", "")),
			", ".join(in_obj.get("participants", []))
		])
	inspector_body.text = "\n".join(lines) if lines.size() > 0 else "当前暂无进行中的交互"

func toggle_commitments_list(cmts: Array) -> void:
	inspector_panel.visible = true
	follow_btn.visible = false
	inspector_title.text = "村中约定列表 (%d)" % cmts.size()
	var lines := PackedStringArray()
	for c in cmts:
		lines.append("• [%s] %s @ %s (%s)" % [
			str(c.get("status", "")),
			str(c.get("reason", "")),
			str(c.get("location_name", "")),
			", ".join(c.get("participants", []))
		])
	inspector_body.text = "\n".join(lines) if lines.size() > 0 else "暂无约定记录"

func toggle_debug() -> void:
	debug_panel.visible = not debug_panel.visible

func toggle_event_history() -> void:
	history_panel.visible = not history_panel.visible
	if history_panel.visible:
		_refresh_event_feed()

func toggle_all_ui() -> void:
	root_control.visible = not root_control.visible

func _weather_name(w: String) -> String:
	match w:
		"clear": return "晴"
		"cloudy": return "多云"
		"rain": return "雨"
		"fog": return "薄雾"
		_: return w

func _season_name(s: String) -> String:
	match s:
		"spring": return "春季"
		"summer": return "夏季"
		"autumn": return "秋季"
		"winter": return "冬季"
		_: return s

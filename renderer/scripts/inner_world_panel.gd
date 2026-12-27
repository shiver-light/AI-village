class_name InnerWorldPanel
extends PanelContainer

signal closed

var _ws: WorldWSClient = null
var _agent_id: String = ""
var _agent_name: String = ""
var _active_tab: int = 1

var _obs_data: Dictionary = {}
var _events_data: Array = []
var _events_total: int = 0
var _events_offset: int = 0
var _events_agent_only: bool = false
var _events_category: String = "all"

var _inter_active: Array = []
var _inter_history: Array = []
var _inter_total: int = 0
var _inter_offset: int = 0
var _inter_agent_only: bool = true
var _inter_state: String = "all"

var _obs_req_seq: int = 0
var _events_req_seq: int = 0
var _inter_req_seq: int = 0

var _title_lbl: Label
var _status_lbl: Label
var _tab_buttons: Array[Button] = []
var _filter_bar: HBoxContainer
var _content: RichTextLabel
var _scroll: ScrollContainer
var _refresh_timer: Timer

func _ready() -> void:
	visible = false
	_build_ui()
	_refresh_timer = Timer.new()
	_refresh_timer.wait_time = 2.0
	_refresh_timer.autostart = true
	_refresh_timer.timeout.connect(_on_refresh_timer)
	add_child(_refresh_timer)

func _build_ui() -> void:
	var vbox := VBoxContainer.new()
	vbox.set_anchors_preset(Control.PRESET_FULL_RECT)
	vbox.add_theme_constant_override("separation", 8)
	add_child(vbox)

	var top := HBoxContainer.new()
	top.add_theme_constant_override("separation", 8)
	vbox.add_child(top)

	_title_lbl = Label.new()
	_title_lbl.text = "世界观察面板 · Inspector"
	_title_lbl.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	_title_lbl.add_theme_color_override("font_color", Color("#343D35"))
	top.add_child(_title_lbl)

	_status_lbl = Label.new()
	_status_lbl.text = ""
	_status_lbl.add_theme_color_override("font_color", Color("#5B665C"))
	top.add_child(_status_lbl)

	var refresh_btn := Button.new()
	refresh_btn.text = "刷新"
	refresh_btn.pressed.connect(func(): _refresh_current_view())
	top.add_child(refresh_btn)

	var close_btn := Button.new()
	close_btn.text = "关闭"
	close_btn.pressed.connect(func():
		visible = false
		closed.emit()
	)
	top.add_child(close_btn)

	var tab_bar := HBoxContainer.new()
	tab_bar.add_theme_constant_override("separation", 6)
	vbox.add_child(tab_bar)

	var tabs := ["世界事件时间线", "居民心理与决策", "双人互动历史", "关系网络与 Partner"]
	for i in range(tabs.size()):
		var btn := Button.new()
		btn.text = tabs[i]
		var idx := i
		btn.pressed.connect(func():
			_active_tab = idx
			_rebuild_filter_bar()
			_refresh_current_view()
		)
		tab_bar.add_child(btn)
		_tab_buttons.append(btn)

	_filter_bar = HBoxContainer.new()
	_filter_bar.add_theme_constant_override("separation", 8)
	vbox.add_child(_filter_bar)

	_scroll = ScrollContainer.new()
	_scroll.size_flags_vertical = Control.SIZE_EXPAND_FILL
	vbox.add_child(_scroll)

	_content = RichTextLabel.new()
	_content.bbcode_enabled = false
	_content.fit_content = true
	_content.selection_enabled = true
	_content.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	_content.add_theme_color_override("default_color", Color("#343D35"))
	_scroll.add_child(_content)

func set_ws_client(ws: WorldWSClient) -> void:
	_ws = ws

func show_observer_for_agent(agent_id: String, agent_name: String, ws: WorldWSClient = null) -> void:
	if ws != null:
		_ws = ws
	var changed := (_agent_id != agent_id)
	_agent_id = agent_id
	_agent_name = agent_name
	if changed:
		_obs_data = {}
		_events_offset = 0
		_inter_offset = 0
	_title_lbl.text = "世界观察面板 · %s (%s)" % [_agent_name, _agent_id]
	visible = true
	_rebuild_filter_bar()
	_refresh_current_view()

func on_live_event(_ev: Dictionary) -> void:
	if visible and _active_tab == 0 and _events_offset == 0:
		_fetch_events()

func _on_refresh_timer() -> void:
	if not visible or _agent_id == "" or _ws == null:
		return
	_refresh_current_view()

func _refresh_current_view() -> void:
	_update_tab_styles()
	match _active_tab:
		0:
			_fetch_events()
		1, 3:
			_fetch_observer()
		2:
			_fetch_interactions()

func _update_tab_styles() -> void:
	for i in range(_tab_buttons.size()):
		_tab_buttons[i].disabled = (i == _active_tab)

func _rebuild_filter_bar() -> void:
	for c in _filter_bar.get_children():
		c.queue_free()
	if _active_tab == 0:
		var scope_btn := Button.new()
		scope_btn.text = "范围: 仅当前居民" if _events_agent_only else "范围: 全部居民"
		scope_btn.pressed.connect(func():
			_events_agent_only = not _events_agent_only
			_events_offset = 0
			_rebuild_filter_bar()
			_fetch_events()
		)
		_filter_bar.add_child(scope_btn)

		var cats := [["all", "全部类别"], ["action", "行动"], ["social", "社交"], ["psych", "心理"], ["relationship", "关系"], ["world", "世界"]]
		for pair in cats:
			var cbtn := Button.new()
			cbtn.text = pair[1]
			cbtn.disabled = (_events_category == pair[0])
			var cat_key: String = pair[0]
			cbtn.pressed.connect(func():
				_events_category = cat_key
				_events_offset = 0
				_rebuild_filter_bar()
				_fetch_events()
			)
			_filter_bar.add_child(cbtn)

		var prev_btn := Button.new()
		prev_btn.text = "上一页"
		prev_btn.pressed.connect(func():
			_events_offset = maxi(0, _events_offset - 30)
			_fetch_events()
		)
		_filter_bar.add_child(prev_btn)

		var next_btn := Button.new()
		next_btn.text = "下一页"
		next_btn.pressed.connect(func():
			if _events_offset + 30 < _events_total:
				_events_offset += 30
				_fetch_events()
		)
		_filter_bar.add_child(next_btn)
	elif _active_tab == 2:
		var iscope := Button.new()
		iscope.text = "范围: 仅当前居民" if _inter_agent_only else "范围: 全村互动"
		iscope.pressed.connect(func():
			_inter_agent_only = not _inter_agent_only
			_inter_offset = 0
			_rebuild_filter_bar()
			_fetch_interactions()
		)
		_filter_bar.add_child(iscope)

		var states := [["all", "全部状态"], ["completed", "已完成"], ["rejected", "已拒绝"], ["cancelled", "已取消"]]
		for pair in states:
			var sbtn := Button.new()
			sbtn.text = pair[1]
			sbtn.disabled = (_inter_state == pair[0])
			var st_key: String = pair[0]
			sbtn.pressed.connect(func():
				_inter_state = st_key
				_inter_offset = 0
				_rebuild_filter_bar()
				_fetch_interactions()
			)
			_filter_bar.add_child(sbtn)

		var iprev := Button.new()
		iprev.text = "上一页"
		iprev.pressed.connect(func():
			_inter_offset = maxi(0, _inter_offset - 25)
			_fetch_interactions()
		)
		_filter_bar.add_child(iprev)

		var inext := Button.new()
		inext.text = "下一页"
		inext.pressed.connect(func():
			if _inter_offset + 25 < _inter_total:
				_inter_offset += 25
				_fetch_interactions()
		)
		_filter_bar.add_child(inext)

func _fetch_observer() -> void:
	if _ws == null or _agent_id == "":
		return
	_obs_req_seq += 1
	var req_seq := _obs_req_seq
	var target_id := _agent_id
	_status_lbl.text = "加载心理观察数据..."
	_ws.fetch_json_with_error("/agents/%s/observer" % target_id, func(data):
		if _agent_id != target_id or _obs_req_seq != req_seq:
			return
		if typeof(data) != TYPE_DICTIONARY:
			_status_lbl.text = "错误: 返回格式异常"
			return
		_obs_data = data
		_status_lbl.text = "已同步"
		_render_current_tab()
	, func(err_msg: String):
		if _agent_id != target_id or _obs_req_seq != req_seq:
			return
		_status_lbl.text = "加载失败: " + err_msg
		_content.text = "请求失败：%s\n请检查引擎是否运行。" % err_msg
	)

func _fetch_events() -> void:
	if _ws == null:
		return
	_events_req_seq += 1
	var req_seq := _events_req_seq
	var target_id := _agent_id
	var qs := "/events?paged=1&limit=30&offset=%d&category=%s" % [_events_offset, _events_category]
	if _events_agent_only and target_id != "":
		qs += "&agent_id=" + target_id
	_status_lbl.text = "加载事件时间线..."
	_ws.fetch_json_with_error(qs, func(data):
		if _events_req_seq != req_seq:
			return
		if typeof(data) != TYPE_DICTIONARY:
			_status_lbl.text = "错误: 事件格式异常"
			return
		_events_data = data.get("events", []) if typeof(data.get("events")) == TYPE_ARRAY else []
		_events_total = int(data.get("total", _events_data.size()))
		_status_lbl.text = "共 %d 条事件" % _events_total
		_render_current_tab()
	, func(err_msg: String):
		if _events_req_seq != req_seq:
			return
		_status_lbl.text = "加载失败: " + err_msg
		_content.text = "事件查询失败：%s" % err_msg
	)

func _fetch_interactions() -> void:
	if _ws == null:
		return
	_inter_req_seq += 1
	var req_seq := _inter_req_seq
	var target_id := _agent_id
	var qs := "/interactions?limit=25&offset=%d&state=%s" % [_inter_offset, _inter_state]
	if _inter_agent_only and target_id != "":
		qs += "&agent_id=" + target_id
	_status_lbl.text = "加载互动历史..."
	_ws.fetch_json_with_error(qs, func(data):
		if _inter_req_seq != req_seq:
			return
		if typeof(data) != TYPE_DICTIONARY:
			_status_lbl.text = "错误: 互动格式异常"
			return
		_inter_active = data.get("active", []) if typeof(data.get("active")) == TYPE_ARRAY else []
		_inter_history = data.get("history", []) if typeof(data.get("history")) == TYPE_ARRAY else []
		_inter_total = int(data.get("total_history", _inter_history.size()))
		_status_lbl.text = "进行中 %d · 历史 %d" % [_inter_active.size(), _inter_total]
		_render_current_tab()
	, func(err_msg: String):
		if _inter_req_seq != req_seq:
			return
		_status_lbl.text = "加载失败: " + err_msg
		_content.text = "互动查询失败：%s" % err_msg
	)

func _render_current_tab() -> void:
	match _active_tab:
		0:
			_content.text = _render_events_timeline()
		1:
			_content.text = _render_psych_and_decisions()
		2:
			_content.text = _render_interactions_history()
		3:
			_content.text = _render_relationships_and_partner()

func _fmt_time(wt: int) -> String:
	var day := int(wt / 86400) + 1
	var sod := wt % 86400
	return "D%d %02d:%02d" % [day, sod / 3600, (sod % 3600) / 60]

func _render_events_timeline() -> String:
	var lines := PackedStringArray()
	lines.append("【世界事件时间线】 (第 %d-%d 条 / 共 %d 条)" % [
		_events_offset + 1 if _events_total > 0 else 0,
		mini(_events_offset + _events_data.size(), _events_total),
		_events_total
	])
	if _events_data.is_empty():
		lines.append("暂无符合条件的事件记录。")
		return "\n".join(lines)
	for ev in _events_data:
		if typeof(ev) != TYPE_DICTIONARY:
			continue
		var wt := int(ev.get("world_time", 0))
		var seq := int(ev.get("sequence", 0))
		var etype := str(ev.get("event_type", ""))
		var summary := str(ev.get("summary", ""))
		var actors: Array = ev.get("actor_ids", []) if typeof(ev.get("actor_ids")) == TYPE_ARRAY else []
		lines.append("#%d [%s] (%s) %s | 参与者: %s" % [seq, _fmt_time(wt), etype, summary, ", ".join(actors)])
	return "\n".join(lines)

func _render_psych_and_decisions() -> String:
	if _obs_data.is_empty():
		return "正在等待观察数据..."
	var lines := PackedStringArray()
	var meta: Dictionary = _obs_data.get("run_meta", {}) if typeof(_obs_data.get("run_meta")) == TYPE_DICTIONARY else {}
	if not meta.is_empty():
		lines.append("【运行信息】 Run=%s | 模式=%s | Seed=%s | 存档=%s | 配置=%s" % [
			str(meta.get("run_id", "")), str(meta.get("psychsexual_mode", "")),
			str(meta.get("seed", "")), str(meta.get("snapshot_source", "")), str(meta.get("characters_config", ""))
		])

	lines.append("\n【Psychosexual 动态状态 (仅观察者可见)】")
	var vp: Dictionary = _obs_data.get("village_psych", {}) if typeof(_obs_data.get("village_psych")) == TYPE_DICTIONARY else {}
	var rt: Dictionary = _obs_data.get("psychsexual_runtime", {}) if typeof(_obs_data.get("psychsexual_runtime")) == TYPE_DICTIONARY else {}
	if vp.has("preset"):
		lines.append("  [VillageAdapter] Preset=%s | Stage=S%d | NTR=S%d | Group=S%d" % [
			str(vp.get("preset", "")), int(vp.get("stage", 0)), int(vp.get("ntr_stage", 0)), int(vp.get("group_stage", 0))
		])
		lines.append("  SES=%.2f  SIS1=%.2f  SIS2=%.2f  APhys=%.2f  AFree=%.2f  UFan=%.2f  UAct=%.2f" % [
			float(vp.get("ses", 0)), float(vp.get("curr_sis1", 0)), float(vp.get("curr_sis2", 0)),
			float(vp.get("a_phys", 0)), float(vp.get("a_free", 0)), float(vp.get("u_fan", 0)), float(vp.get("u_act", 0))
		])
		lines.append("  ShameMode=%s | Dependence=%.2f | Habituation=%.2f | AlphaGap=%.2f | Last=%s (%s) | Block=%s" % [
			str(vp.get("shame_mode", "Normal")), float(vp.get("dependence", 0)), float(vp.get("habituation", 0)),
			float(vp.get("curr_alpha_gap", 0)), str(vp.get("last_action", "")), str(vp.get("last_concrete_id", "")), str(vp.get("block_reason", ""))
		])
	elif not rt.is_empty():
		lines.append("  [Runtime:%s] Mode=%s | Stage=S%d | NTR=S%d | Group=S%d" % [
			str(rt.get("trait_source", "")), str(rt.get("mode", "")),
			int(rt.get("stage", 0)), int(rt.get("ntr_stage", 0)), int(rt.get("group_stage", 0))
		])
		lines.append("  SES=%.2f  SIS1=%.2f  SIS2=%.2f  APhys=%.2f  AFree=%.2f  UFan=%.2f  UAct=%.2f" % [
			float(rt.get("ses", 0)), float(rt.get("sis1", 0)), float(rt.get("sis2", 0)),
			float(rt.get("a_phys", 0)), float(rt.get("a_free", 0)), float(rt.get("u_fan", 0)), float(rt.get("u_act", 0))
		])
		lines.append("  ShameMode=%s | Dependence=%.2f | AlphaGap=%.2f | Last=%s | Block=%s" % [
			str(rt.get("shame_mode", "Normal")), float(rt.get("dependence", 0)),
			float(rt.get("curr_alpha_gap", 0)), str(rt.get("last_action", "")), str(rt.get("block_reason", ""))
		])
	else:
		lines.append("  该居民当前无 Psychosexual 运行状态（未成年或未启用）。")

	lines.append("\n【情绪与基础心理】")
	var emos = _obs_data.get("active_emotions", [])
	if typeof(emos) == TYPE_ARRAY and not emos.is_empty():
		var e_parts := PackedStringArray()
		for i in range(mini(6, emos.size())):
			var e: Dictionary = emos[i]
			e_parts.append("%s:%.2f" % [str(e.get("emotion", e.get("type", ""))), float(e.get("intensity", 0))])
		lines.append("  活跃情绪: " + ", ".join(e_parts))
	else:
		lines.append("  活跃情绪: 平静")

	var bds = _obs_data.get("decision_breakdowns", [])
	lines.append("\n【行为决策与候选意图】")
	if typeof(bds) == TYPE_ARRAY and not bds.is_empty():
		for i in range(mini(5, bds.size())):
			var bd: Dictionary = bds[i]
			lines.append("  • %s -> %s (效用 %.2f) | %s" % [
				str(bd.get("action_type", "")), str(bd.get("target", "")),
				float(bd.get("score", bd.get("utility", 0))), str(bd.get("reason", ""))
			])
	else:
		lines.append("  暂无决策分解记录。")

	lines.append("\n【近期心理日志 (observer-only)】")
	var logs = _obs_data.get("recent_psych_logs", [])
	if typeof(logs) == TYPE_ARRAY and not logs.is_empty():
		for i in range(logs.size() - 1, maxi(-1, logs.size() - 15), -1):
			var lg: Dictionary = logs[i]
			lines.append("  [%s][%s] Action=%s(%s) Block=%s Evo=%s | SIS1=%.2f AFree=%.2f UAct=%.2f" % [
				_fmt_time(int(lg.get("world_time", 0))), str(lg.get("source", "")),
				str(lg.get("selected_action", "")), str(lg.get("concrete_id", "")),
				str(lg.get("block_reason", "")), str(lg.get("evo_event", "")),
				float(lg.get("sis1", 0)), float(lg.get("a_free", 0)), float(lg.get("u_act", 0))
			])
	else:
		lines.append("  暂无持久化心理日志。")
	return "\n".join(lines)

func _render_interactions_history() -> String:
	var lines := PackedStringArray()
	lines.append("【当前进行中互动 (%d)】" % _inter_active.size())
	if _inter_active.is_empty():
		lines.append("  暂无进行中的互动。")
	for in_obj in _inter_active:
		lines.append(_format_interaction(in_obj))

	lines.append("\n【历史互动记录 (%d-%d / 共 %d 条)】" % [
		_inter_offset + 1 if _inter_total > 0 else 0,
		mini(_inter_offset + _inter_history.size(), _inter_total),
		_inter_total
	])
	if _inter_history.is_empty():
		lines.append("  暂无历史互动记录。")
	for in_obj in _inter_history:
		lines.append(_format_interaction(in_obj))
	return "\n".join(lines)

func _format_interaction(in_obj: Dictionary) -> String:
	var parts: Array = in_obj.get("participants", []) if typeof(in_obj.get("participants")) == TYPE_ARRAY else []
	var head := "• [%s] %s (%s) @ %s | 参与者: %s | 发起: %s" % [
		_fmt_time(int(in_obj.get("created_at", 0))),
		str(in_obj.get("type", "")),
		str(in_obj.get("state", "")),
		str(in_obj.get("location_name", "")),
		", ".join(parts),
		str(in_obj.get("initiator_id", ""))
	]
	var turns: Array = in_obj.get("turns", []) if typeof(in_obj.get("turns")) == TYPE_ARRAY else []
	if turns.is_empty():
		return head
	var t_lines := PackedStringArray([head])
	for t in turns:
		if typeof(t) != TYPE_DICTIONARY:
			continue
		t_lines.append("    T%d %s [%s/%s]: %s" % [
			int(t.get("turn_index", 0)), str(t.get("speaker_name", "")),
			str(t.get("tone", "")), str(t.get("outcome", "")), str(t.get("summary", ""))
		])
	return "\n".join(t_lines)

func _render_relationships_and_partner() -> String:
	if _obs_data.is_empty():
		return "正在等待关系数据..."
	var ps: Dictionary = _obs_data.get("partner_status", {}) if typeof(_obs_data.get("partner_status")) == TYPE_DICTIONARY else {}
	var lines := PackedStringArray()

	var partner = ps.get("confirmed_partner", null)
	if typeof(partner) == TYPE_DICTIONARY and not partner.is_empty():
		lines.append("【Partner (已确认伴侣)】: %s (%s) [%s]" % [
			str(partner.get("agent_name", "")), str(partner.get("agent_id", "")), str(partner.get("status", "RomanticPartner"))
		])
	else:
		lines.append("【Partner (已确认伴侣)】: 无伴侣")

	var cur = ps.get("current_interaction_target", null)
	if typeof(cur) == TYPE_DICTIONARY and not cur.is_empty():
		lines.append("【当前互动对象】: %s (%s) [%s · %s]" % [
			str(cur.get("agent_name", "")), str(cur.get("agent_id", "")), str(cur.get("interaction_type", "")), str(cur.get("state", ""))
		])
	else:
		lines.append("【当前互动对象】: 无")

	lines.append("\n【朋友 (Friends)】")
	var friends: Array = ps.get("friends", []) if typeof(ps.get("friends")) == TYPE_ARRAY else []
	if friends.is_empty():
		lines.append("  暂无")
	for f in friends:
		lines.append("  • %s (%s): 熟悉%.0f 好感%.0f 信任%.0f" % [
			str(f.get("agent_name", "")), str(f.get("agent_id", "")),
			float(f.get("familiarity", 0)), float(f.get("affection", 0)), float(f.get("trust", 0))
		])

	lines.append("\n【浪漫兴趣 (Romantic Interests)】")
	var roms: Array = ps.get("romantic_interests", []) if typeof(ps.get("romantic_interests")) == TYPE_ARRAY else []
	if roms.is_empty():
		lines.append("  暂无")
	for r in roms:
		lines.append("  • %s (%s): 浪漫吸引%.0f 好感%.0f" % [
			str(r.get("agent_name", "")), str(r.get("agent_id", "")),
			float(r.get("attraction", 0)), float(r.get("affection", 0))
		])

	lines.append("\n【性吸引 (Sexual Attractions)】")
	var sexs: Array = ps.get("sexual_attractions", []) if typeof(ps.get("sexual_attractions")) == TYPE_ARRAY else []
	if sexs.is_empty():
		lines.append("  暂无")
	for s in sexs:
		lines.append("  • %s (%s): 性吸引%.2f 浪漫%.2f 显著性%.2f" % [
			str(s.get("agent_name", "")), str(s.get("agent_id", "")),
			float(s.get("sexual", 0)), float(s.get("romantic", 0)), float(s.get("salience", 0))
		])

	lines.append("\n【居住安排与关系维度 (Living Arrangement)】")
	var livings: Array = ps.get("living_arrangements", []) if typeof(ps.get("living_arrangements")) == TYPE_ARRAY else []
	if livings.is_empty():
		lines.append("  当前居住状态: 独立居住 (independent)")
	else:
		for lv in livings:
			if typeof(lv) != TYPE_DICTIONARY:
				continue
			lines.append("  • %s <-> %s | 模式=%s | 共同居所=%s | 预期落差=%.2f" % [
				str(lv.get("agent_a", "")), str(lv.get("agent_b", "")),
				str(lv.get("mode", "independent")), str(lv.get("shared_home_id", "各自独立")),
				float(lv.get("expectation_gap", 0))
			])
			lines.append("    解耦维度: 浪漫=%s | 性关系=%s | 情感依恋=%.2f | 关系承诺=%.2f" % [
				str(lv.get("romantic_confirmed", false)), str(lv.get("sexual_relation", false)),
				float(lv.get("attachment_score", 0)), float(lv.get("commitment_level", 0))
			])
			var hist: Array = lv.get("history", []) if typeof(lv.get("history")) == TYPE_ARRAY else []
			for i in range(maxi(0, hist.size() - 5), hist.size()):
				var h: Dictionary = hist[i]
				lines.append("    [%s] %s -> %s (%s)" % [
					_fmt_time(int(h.get("world_time", 0))), str(h.get("from_mode", "")),
					str(h.get("to_mode", "")), str(h.get("reason", ""))
				])

	lines.append("\n【全量关系明细】")
	var rels: Array = ps.get("relationships", []) if typeof(ps.get("relationships")) == TYPE_ARRAY else []
	if rels.is_empty():
		lines.append("  暂无关系记录")
	for rel in rels:
		lines.append("  • %s (%s): 熟悉%.0f 好感%.0f 信任%.0f 尊重%.0f 吸引%.0f" % [
			str(rel.get("target_name", "")), str(rel.get("target_id", "")),
			float(rel.get("familiarity", 0)), float(rel.get("affection", 0)),
			float(rel.get("trust", 0)), float(rel.get("respect", 0)), float(rel.get("attraction", 0))
		])
	return "\n".join(lines)

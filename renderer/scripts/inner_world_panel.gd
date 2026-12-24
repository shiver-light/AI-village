class_name InnerWorldPanel
extends PanelContainer

var _agent_id: String = ""
var _agent_name: String = ""
var _psych_data: Dictionary = {}
var _active_tab: int = 0

var _title_lbl: Label
var _tab_bar: HBoxContainer
var _content: RichTextLabel
var _bars_box: VBoxContainer
var _scroll: ScrollContainer

func _ready() -> void:
	visible = false
	_build_ui()

func _build_ui() -> void:
	var vbox := VBoxContainer.new()
	vbox.set_anchors_preset(Control.PRESET_FULL_RECT)
	vbox.add_theme_constant_override("separation", 8)
	add_child(vbox)

	var top := HBoxContainer.new()
	vbox.add_child(top)

	_title_lbl = Label.new()
	_title_lbl.text = "内心 · Inner World"
	_title_lbl.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	_title_lbl.add_theme_color_override("font_color", Color("#343D35"))
	top.add_child(_title_lbl)

	var close_btn := Button.new()
	close_btn.text = "关闭"
	close_btn.pressed.connect(func(): visible = false)
	top.add_child(close_btn)

	_tab_bar = HBoxContainer.new()
	_tab_bar.add_theme_constant_override("separation", 6)
	vbox.add_child(_tab_bar)

	var tabs := ["当下", "自我画像", "镜中自我", "心理冲突", "心理轨迹", "行为背后", "基础驱力", "性心理", "身份偏好", "人际吸引", "四层认知", "经历成长", "关系认知", "追求决策", "亲密心理", "自主与同意", "关系形式", "多元网络", "亲密后效", "信息与秘密"]
	for i in range(tabs.size()):
		var btn := Button.new()
		btn.text = tabs[i]
		var idx := i
		btn.pressed.connect(func():
			_active_tab = idx
			_render_tab()
		)
		_tab_bar.add_child(btn)

	_scroll = ScrollContainer.new()
	_scroll.size_flags_vertical = Control.SIZE_EXPAND_FILL
	vbox.add_child(_scroll)

	var inner := VBoxContainer.new()
	inner.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	_scroll.add_child(inner)

	_bars_box = VBoxContainer.new()
	_bars_box.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	inner.add_child(_bars_box)

	_content = RichTextLabel.new()
	_content.fit_content = true
	_content.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	_content.add_theme_color_override("default_color", Color("#343D35"))
	inner.add_child(_content)

var _attr_data: Array = []
var _meta_data: Dictionary = {}
var _dev_data: Dictionary = {}
var _relcog_data: Dictionary = {}
var _courtship_data: Dictionary = {}
var _intimacy_data: Dictionary = {}
var _autonomy_data: Dictionary = {}
var _network_data: Dictionary = {}
var _post_intimacy_data: Dictionary = {}
var _knowledge_data: Dictionary = {}

func show_for_agent(agent_id: String, agent_name: String, data: Dictionary, attr_data: Array = [], meta_data: Dictionary = {}, dev_data: Dictionary = {}, relcog_data: Dictionary = {}, courtship_data: Dictionary = {}, intimacy_data: Dictionary = {}, autonomy_data: Dictionary = {}, network_data: Dictionary = {}, post_intimacy_data: Dictionary = {}, knowledge_data: Dictionary = {}) -> void:
	_agent_id = agent_id
	_agent_name = agent_name
	_psych_data = data
	_attr_data = attr_data
	_meta_data = meta_data
	_dev_data = dev_data
	_relcog_data = relcog_data
	_courtship_data = courtship_data
	_intimacy_data = intimacy_data
	_autonomy_data = autonomy_data
	_network_data = network_data
	_post_intimacy_data = post_intimacy_data
	_knowledge_data = knowledge_data
	_title_lbl.text = "%s · 内心世界 (Phase 3.5A-C3F)" % agent_name
	visible = true
	_render_tab()

func _clear_bars() -> void:
	for c in _bars_box.get_children():
		c.queue_free()

func _add_bar(label_text: String, val: float, col: Color, detail: String = "") -> void:
	var row := HBoxContainer.new()
	row.add_theme_constant_override("separation", 8)
	var lbl := Label.new()
	lbl.custom_minimum_size = Vector2(140, 0)
	lbl.text = label_text
	lbl.add_theme_color_override("font_color", Color("#343D35"))
	row.add_child(lbl)

	var pb := ProgressBar.new()
	pb.min_value = 0.0
	pb.max_value = 100.0
	pb.value = clampf(val * 100.0, 0.0, 100.0)
	pb.custom_minimum_size = Vector2(180, 16)
	pb.modulate = col
	row.add_child(pb)

	var d_lbl := Label.new()
	d_lbl.text = detail if detail != "" else ("%.0f" % (val * 100.0))
	d_lbl.add_theme_color_override("font_color", Color("#343D35", 0.85))
	row.add_child(d_lbl)
	_bars_box.add_child(row)

func _render_tab() -> void:
	_clear_bars()
	_content.text = ""
	if _psych_data.is_empty():
		_content.text = "正在加载心理数据..."
		return

	var sc: Dictionary = _psych_data.get("self_concept", {})
	var core: Dictionary = sc.get("core", {})
	var mood: Dictionary = _psych_data.get("mood", {})

	match _active_tab:
		0: # 当下
			_content.text = (
				"心境 (VAD)：愉悦 %.2f  |  唤醒 %.2f  |  掌控 %.2f\n" % [float(mood.get("valence", 0)), float(mood.get("arousal", 0)), float(mood.get("dominance", 0))] +
				"核心自我：自尊 %.0f%%  |  自我效能 %.0f%%  |  自我接纳 %.0f%%  |  主观控制 %.0f%%\n\n" % [
					float(core.get("self_esteem", 0))*100, float(core.get("self_efficacy", 0))*100,
					float(core.get("self_acceptance", 0))*100, float(core.get("perceived_control", 0))*100
				]
			)
			var eps: Dictionary = _psych_data.get("episodes", {})
			if eps.is_empty():
				_content.text += "当前无显著复杂情绪波动，处于平稳状态。\n"
			else:
				for k in eps:
					var ep: Dictionary = eps[k]
					if bool(ep.get("active", false)):
						var t_str := str(ep.get("target_id", "self"))
						_add_bar("%s (%s)" % [str(ep.get("emotion_type", "")), t_str], float(ep.get("intensity", 0)), Color("#5A768C"), str(ep.get("reason", "")))
			var tends: Array = _psych_data.get("tendencies", [])
			if tends.size() > 0:
				_content.text += "\n当前主要行动倾向：\n"
				for t in tends:
					_content.text += "  • %s (%.0f%%) ← %s\n" % [str(t.get("type", "")), float(t.get("strength", 0))*100, str(t.get("source_emotion", ""))]
		1: # 自我画像 (16 dimensions)
			var dims: Dictionary = sc.get("dimensions", {})
			_content.text = "16 维自我画像（现实自我 / 理想自我 / 应该自我 / 展示自我）：\n"
			for dim_id in dims:
				var d: Dictionary = dims[dim_id]
				var desc := "实际%.0f / 理想%.0f / 应该%.0f / 展示%.0f" % [
					float(d.get("actual", 0))*100, float(d.get("ideal", 0))*100,
					float(d.get("ought", 0))*100, float(d.get("presented", 0))*100
				]
				_add_bar(dim_id, float(d.get("actual", 0)), Color("#5E8068"), desc)
		2: # 镜中自我
			var refs: Dictionary = sc.get("reflected", {})
			if refs.is_empty():
				_content.text = "尚未从明确可感知的反馈中形成对他人的镜中自我评价（保持未知）。"
			else:
				var lines := PackedStringArray(["镜中自我（主观推测他人眼中的自己）："])
				for k in refs:
					var re: Dictionary = refs[k]
					if bool(re.get("known", false)):
						lines.append("  • %s 眼中的 [%s]：%.0f%% (可信度 %.0f%%)" % [
							str(re.get("observer_id", "")), str(re.get("dimension_id", "")),
							float(re.get("value", 0))*100, float(re.get("confidence", 0))*100
						])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		15: # 自主与同意 (Autonomy, Willingness, Boundaries & Mutual Consent)
			var prof: Dictionary = _autonomy_data.get("profile", {})
			var wills: Array = _autonomy_data.get("willingness", [])
			var ctxs: Array = _autonomy_data.get("contexts", [])
			if prof.is_empty() and wills.is_empty():
				_content.text = "暂无自主性、情境意愿与同意记录。"
			else:
				var lines := PackedStringArray([
					"自主性画像：自我主张%.0f%% | 讨好倾向%.0f%% | 自我沉默%.0f%% | 心理安全%.0f%%" % [
						float(prof.get("assertiveness", 0.0))*100.0,
						float(prof.get("people_pleasing", 0.0))*100.0,
						float(prof.get("self_silencing", 0.0))*100.0,
						float(prof.get("psychological_safety", 0.0))*100.0
					]
				])
				for w in wills:
					var mot: Dictionary = w.get("motivation", {})
					lines.append("  • 对 %s [%s]: 意愿=%s | 自主动机%.2f | 受控动机%.2f" % [
						str(w.get("counterparty_id", "")),
						str(w.get("scope", "")),
						str(w.get("status", "")),
						float(mot.get("autonomous_motivation", 0.0)),
						float(mot.get("controlled_motivation", 0.0))
					])
				for c in ctxs:
					lines.append("  • 同意上下文 %s [%s v%s]: %s" % [
						str(c.get("interaction_id", "")),
						str(c.get("scope", "")),
						str(c.get("context_version", 1)),
						str(c.get("current_status", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		11: # 经历成长 (5-Layer Preferences, Self-Discovery, Habits, Life Milestones & Narrative)
			if _dev_data.is_empty():
				_content.text = "暂无经历学习与个人成长数据。"
			else:
				var lines := PackedStringArray(["五层偏好对比（自我认知 / 行为揭示 / 体验偏好 / 理想偏好）："])
				var prefs: Dictionary = _dev_data.get("preferences", {})
				var per: Dictionary = prefs.get("perceived", {})
				var rev: Dictionary = prefs.get("revealed", {})
				var exp_p: Dictionary = prefs.get("experienced", {})
				var idl: Dictionary = prefs.get("idealized", {})
				for attr in per:
					var p_v := float(per.get(attr, {}).get("preferred_value", 0))
					var r_v := float(rev.get(attr, {}).get("preferred_value", 0.5))
					var e_v := float(exp_p.get(attr, {}).get("preferred_value", 0.5))
					var i_v := float(idl.get(attr, {}).get("preferred_value", 0.5))
					lines.append("  • %s: 认知%.2f | 行为%.2f | 体验%.2f | 理想%.2f" % [attr, p_v, r_v, e_v, i_v])
				var disc: Array = _dev_data.get("discoveries", [])
				if disc.size() > 0:
					lines.append("\n自我发现与认知修正：")
					for d in disc:
						lines.append("  • [%s] %s: 原认知%.2f -> 体验%.2f" % [str(d.get("decision", "")), str(d.get("preference_domain", "")), float(d.get("previous_belief", 0)), float(d.get("alternative_belief", 0))])
				var nar: Array = _dev_data.get("narrative", [])
				if nar.size() > 0:
					lines.append("\n个人叙事与人生节点：")
					for nline in nar:
						lines.append("  • " + str(nline))
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		15: # 自主与同意 (Autonomy, Willingness, Boundaries & Mutual Consent)
			var prof: Dictionary = _autonomy_data.get("profile", {})
			var wills: Array = _autonomy_data.get("willingness", [])
			var ctxs: Array = _autonomy_data.get("contexts", [])
			if prof.is_empty() and wills.is_empty():
				_content.text = "暂无自主性、情境意愿与同意记录。"
			else:
				var lines := PackedStringArray([
					"自主性画像：自我主张%.0f%% | 讨好倾向%.0f%% | 自我沉默%.0f%% | 心理安全%.0f%%" % [
						float(prof.get("assertiveness", 0.0))*100.0,
						float(prof.get("people_pleasing", 0.0))*100.0,
						float(prof.get("self_silencing", 0.0))*100.0,
						float(prof.get("psychological_safety", 0.0))*100.0
					]
				])
				for w in wills:
					var mot: Dictionary = w.get("motivation", {})
					lines.append("  • 对 %s [%s]: 意愿=%s | 自主动机%.2f | 受控动机%.2f" % [
						str(w.get("counterparty_id", "")),
						str(w.get("scope", "")),
						str(w.get("status", "")),
						float(mot.get("autonomous_motivation", 0.0)),
						float(mot.get("controlled_motivation", 0.0))
					])
				for c in ctxs:
					lines.append("  • 同意上下文 %s [%s v%s]: %s" % [
						str(c.get("interaction_id", "")),
						str(c.get("scope", "")),
						str(c.get("context_version", 1)),
						str(c.get("current_status", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		12: # 关系认知 (Bidirectional Perception, Meta-Perception, Discrepancy, Agreements & Boundaries)
			var pairs: Array = _relcog_data.get("pairs", [])
			var bounds: Array = _relcog_data.get("boundaries", [])
			if pairs.is_empty() and bounds.is_empty():
				_content.text = "暂无关系认知与共同约定数据。"
			else:
				var lines := PackedStringArray(["双向关系认知与约定："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var my_dir: Dictionary = p.get("direction_a_to_b", {}) if a_id == _agent_id else p.get("direction_b_to_a", {})
					var other_id := b_id if a_id == _agent_id else a_id
					var belief: Dictionary = my_dir.get("belief", {})
					var meta: Dictionary = my_dir.get("meta_perception", {})
					var disc: Dictionary = p.get("discrepancy", {})
					var ags: Array = p.get("agreements", [])
					lines.append("  • 对 %s: 认知=%s (置信%.0f%%) | 猜测对方好感%.0f%% | 认知差%.2f%s" % [
						other_id,
						str(belief.get("primary_label", "Unknown")),
						float(belief.get("confidence", 0.0)) * 100.0,
						float(meta.get("believed_target_affection", 0.0)) * 100.0,
						float(disc.get("actual_perception_gap", 0.0)),
						" [多元无知]" if bool(disc.get("pluralistic_ignorance", false)) else ""
					])
					for ag in ags:
						lines.append("    ↳ 约定[%s]: %s" % [str(ag.get("agreement_type", "")), str(ag.get("status", ""))])
				if not bounds.is_empty():
					lines.append("\n个人关系边界：")
					for bd in bounds:
						lines.append("  • 对 %s: %s (%s, 强度%.0f%%)" % [str(bd.get("target_id", "")), str(bd.get("boundary_type", "")), str(bd.get("visibility", "")), float(bd.get("severity", 0.0)) * 100.0])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		15: # 自主与同意 (Autonomy, Willingness, Boundaries & Mutual Consent)
			var prof: Dictionary = _autonomy_data.get("profile", {})
			var wills: Array = _autonomy_data.get("willingness", [])
			var ctxs: Array = _autonomy_data.get("contexts", [])
			if prof.is_empty() and wills.is_empty():
				_content.text = "暂无自主性、情境意愿与同意记录。"
			else:
				var lines := PackedStringArray([
					"自主性画像：自我主张%.0f%% | 讨好倾向%.0f%% | 自我沉默%.0f%% | 心理安全%.0f%%" % [
						float(prof.get("assertiveness", 0.0))*100.0,
						float(prof.get("people_pleasing", 0.0))*100.0,
						float(prof.get("self_silencing", 0.0))*100.0,
						float(prof.get("psychological_safety", 0.0))*100.0
					]
				])
				for w in wills:
					var mot: Dictionary = w.get("motivation", {})
					lines.append("  • 对 %s [%s]: 意愿=%s | 自主动机%.2f | 受控动机%.2f" % [
						str(w.get("counterparty_id", "")),
						str(w.get("scope", "")),
						str(w.get("status", "")),
						float(mot.get("autonomous_motivation", 0.0)),
						float(mot.get("controlled_motivation", 0.0))
					])
				for c in ctxs:
					lines.append("  • 同意上下文 %s [%s v%s]: %s" % [
						str(c.get("interaction_id", "")),
						str(c.get("scope", "")),
						str(c.get("context_version", 1)),
						str(c.get("current_status", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		13: # 追求决策 (Courtship & Romantic Decision Inspector)
			var states: Array = _courtship_data.get("states", [])
			var invs: Array = _courtship_data.get("invitations", [])
			if states.is_empty() and invs.is_empty():
				_content.text = "暂无浪漫兴趣、信号博弈与邀约决策数据。"
			else:
				var lines := PackedStringArray(["浪漫兴趣与追求状态："])
				for st in states:
					var mot: Dictionary = st.get("motivation", {})
					lines.append("  • 对 %s: 兴趣%.2f | 发展意愿%.2f | 追求[%s] | 表达[%s] | 提议[%s]" % [
						str(st.get("target_id", "")),
						float(mot.get("romantic_interest", 0.0)),
						float(mot.get("relationship_desire", 0.0)),
						str(st.get("pursuit_state", "")),
						str(st.get("expression_state", "")),
						str(st.get("proposal_state", ""))
					])
					var evals: Array = st.get("last_evaluations", [])
					var max_show := mini(3, evals.size())
					for i in range(max_show):
						var ev: Dictionary = evals[i]
						var status_str := "效用%.2f" % float(ev.get("final_utility", 0.0)) if bool(ev.get("allowed", false)) else ("禁止:" + str(ev.get("disallowed_reason", "")))
						lines.append("    ↳ 候选 %s: %s" % [str(ev.get("action", "")), status_str])
				if not invs.is_empty():
					lines.append("\n邀约记录：")
					for inv in invs:
						lines.append("  • [%s] %s (%s -> %s)" % [str(inv.get("status", "")), str(inv.get("activity", "")), str(inv.get("sender_id", "")), str(inv.get("proposed_location", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		15: # 自主与同意 (Autonomy, Willingness, Boundaries & Mutual Consent)
			var prof: Dictionary = _autonomy_data.get("profile", {})
			var wills: Array = _autonomy_data.get("willingness", [])
			var ctxs: Array = _autonomy_data.get("contexts", [])
			if prof.is_empty() and wills.is_empty():
				_content.text = "暂无自主性、情境意愿与同意记录。"
			else:
				var lines := PackedStringArray([
					"自主性画像：自我主张%.0f%% | 讨好倾向%.0f%% | 自我沉默%.0f%% | 心理安全%.0f%%" % [
						float(prof.get("assertiveness", 0.0))*100.0,
						float(prof.get("people_pleasing", 0.0))*100.0,
						float(prof.get("self_silencing", 0.0))*100.0,
						float(prof.get("psychological_safety", 0.0))*100.0
					]
				])
				for w in wills:
					var mot: Dictionary = w.get("motivation", {})
					lines.append("  • 对 %s [%s]: 意愿=%s | 自主动机%.2f | 受控动机%.2f" % [
						str(w.get("counterparty_id", "")),
						str(w.get("scope", "")),
						str(w.get("status", "")),
						float(mot.get("autonomous_motivation", 0.0)),
						float(mot.get("controlled_motivation", 0.0))
					])
				for c in ctxs:
					lines.append("  • 同意上下文 %s [%s v%s]: %s" % [
						str(c.get("interaction_id", "")),
						str(c.get("scope", "")),
						str(c.get("context_version", 1)),
						str(c.get("current_status", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		14: # 亲密心理 (Intimacy Psychology, Emotional Coupling, Dual Control & Attachment)
			var states: Array = _intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密心理与情感耦合数据。"
			else:
				var lines := PackedStringArray(["亲密心理、双重控制与依恋动态："])
				for st in states:
					var dc: Dictionary = st.get("dual_control", {})
					var att: Dictionary = st.get("attachment", {})
					var cf: Dictionary = st.get("conflict", {})
					lines.append("  • 对 %s: 情感亲密%.2f | 欲望%.2f (张力%.2f) | 依恋[%s 焦虑%.2f 回避%.2f] | 冲突[%s]" % [
						str(st.get("target_id", "")),
						float(st.get("emotional_intimacy", 0.0)),
						float(dc.get("effective_desire", 0.0)),
						float(dc.get("internal_tension", 0.0)),
						str(att.get("derived_style_label", "")),
						float(att.get("attachment_anxiety", 0.0)),
						float(att.get("attachment_avoidance", 0.0)),
						str(cf.get("current_mode", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		15: # 自主与同意 (Autonomy, Willingness, Boundaries & Mutual Consent)
			var prof: Dictionary = _autonomy_data.get("profile", {})
			var wills: Array = _autonomy_data.get("willingness", [])
			var ctxs: Array = _autonomy_data.get("contexts", [])
			if prof.is_empty() and wills.is_empty():
				_content.text = "暂无自主性、情境意愿与同意记录。"
			else:
				var lines := PackedStringArray([
					"自主性画像：自我主张%.0f%% | 讨好倾向%.0f%% | 自我沉默%.0f%% | 心理安全%.0f%%" % [
						float(prof.get("assertiveness", 0.0))*100.0,
						float(prof.get("people_pleasing", 0.0))*100.0,
						float(prof.get("self_silencing", 0.0))*100.0,
						float(prof.get("psychological_safety", 0.0))*100.0
					]
				])
				for w in wills:
					var mot: Dictionary = w.get("motivation", {})
					lines.append("  • 对 %s [%s]: 意愿=%s | 自主动机%.2f | 受控动机%.2f" % [
						str(w.get("counterparty_id", "")),
						str(w.get("scope", "")),
						str(w.get("status", "")),
						float(mot.get("autonomous_motivation", 0.0)),
						float(mot.get("controlled_motivation", 0.0))
					])
				for c in ctxs:
					lines.append("  • 同意上下文 %s [%s v%s]: %s" % [
						str(c.get("interaction_id", "")),
						str(c.get("scope", "")),
						str(c.get("context_version", 1)),
						str(c.get("current_status", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		3: # 心理冲突
			var confs: Array = _psych_data.get("conflicts", [])
			if confs.is_empty():
				_content.text = "当前无未解决的心理冲突，内心保持平静。"
			else:
				for c in confs:
					var st := "已平复" if int(c.get("resolved_at", 0)) > 0 else "持续中"
					_add_bar("%s [%s]" % [str(c.get("conflict_type", "")), st], float(c.get("tension", 0)), Color("#B09352"),
						"%s (%.0f%%) vs %s (%.0f%%)" % [str(c.get("motive_a", "")), float(c.get("strength_a", 0))*100, str(c.get("motive_b", "")), float(c.get("strength_b", 0))*100])
		4: # 心理轨迹
			var traces: Array = _psych_data.get("recent_traces", [])
			if traces.is_empty():
				_content.text = "暂无重要心理事件轨迹。"
			else:
				var lines := PackedStringArray()
				for i in range(traces.size() - 1, -1, -1):
					var tr: Dictionary = traces[i]
					var wt := int(tr.get("world_time", 0)) % 86400
					var attr: Dictionary = tr.get("attribution", {})
					lines.append("%02d:%02d  [%s] 归因:%s (内因%.0f%%) -> %s" % [
						wt / 3600, (wt % 3600) / 60,
						str(tr.get("event_type", "")),
						str(attr.get("cause_type", "Unknown")),
						float(attr.get("internal", 0))*100,
						str(tr.get("summary", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		15: # 自主与同意 (Autonomy, Willingness, Boundaries & Mutual Consent)
			var prof: Dictionary = _autonomy_data.get("profile", {})
			var wills: Array = _autonomy_data.get("willingness", [])
			var ctxs: Array = _autonomy_data.get("contexts", [])
			if prof.is_empty() and wills.is_empty():
				_content.text = "暂无自主性、情境意愿与同意记录。"
			else:
				var lines := PackedStringArray([
					"自主性画像：自我主张%.0f%% | 讨好倾向%.0f%% | 自我沉默%.0f%% | 心理安全%.0f%%" % [
						float(prof.get("assertiveness", 0.0))*100.0,
						float(prof.get("people_pleasing", 0.0))*100.0,
						float(prof.get("self_silencing", 0.0))*100.0,
						float(prof.get("psychological_safety", 0.0))*100.0
					]
				])
				for w in wills:
					var mot: Dictionary = w.get("motivation", {})
					lines.append("  • 对 %s [%s]: 意愿=%s | 自主动机%.2f | 受控动机%.2f" % [
						str(w.get("counterparty_id", "")),
						str(w.get("scope", "")),
						str(w.get("status", "")),
						float(mot.get("autonomous_motivation", 0.0)),
						float(mot.get("controlled_motivation", 0.0))
					])
				for c in ctxs:
					lines.append("  • 同意上下文 %s [%s v%s]: %s" % [
						str(c.get("interaction_id", "")),
						str(c.get("scope", "")),
						str(c.get("context_version", 1)),
						str(c.get("current_status", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		11: # 经历成长 (5-Layer Preferences, Self-Discovery, Habits, Life Milestones & Narrative)
			if _dev_data.is_empty():
				_content.text = "暂无经历学习与个人成长数据。"
			else:
				var lines := PackedStringArray(["五层偏好对比（自我认知 / 行为揭示 / 体验偏好 / 理想偏好）："])
				var prefs: Dictionary = _dev_data.get("preferences", {})
				var per: Dictionary = prefs.get("perceived", {})
				var rev: Dictionary = prefs.get("revealed", {})
				var exp_p: Dictionary = prefs.get("experienced", {})
				var idl: Dictionary = prefs.get("idealized", {})
				for attr in per:
					var p_v := float(per.get(attr, {}).get("preferred_value", 0))
					var r_v := float(rev.get(attr, {}).get("preferred_value", 0.5))
					var e_v := float(exp_p.get(attr, {}).get("preferred_value", 0.5))
					var i_v := float(idl.get(attr, {}).get("preferred_value", 0.5))
					lines.append("  • %s: 认知%.2f | 行为%.2f | 体验%.2f | 理想%.2f" % [attr, p_v, r_v, e_v, i_v])
				var disc: Array = _dev_data.get("discoveries", [])
				if disc.size() > 0:
					lines.append("\n自我发现与认知修正：")
					for d in disc:
						lines.append("  • [%s] %s: 原认知%.2f -> 体验%.2f" % [str(d.get("decision", "")), str(d.get("preference_domain", "")), float(d.get("previous_belief", 0)), float(d.get("alternative_belief", 0))])
				var nar: Array = _dev_data.get("narrative", [])
				if nar.size() > 0:
					lines.append("\n个人叙事与人生节点：")
					for nline in nar:
						lines.append("  • " + str(nline))
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		15: # 自主与同意 (Autonomy, Willingness, Boundaries & Mutual Consent)
			var prof: Dictionary = _autonomy_data.get("profile", {})
			var wills: Array = _autonomy_data.get("willingness", [])
			var ctxs: Array = _autonomy_data.get("contexts", [])
			if prof.is_empty() and wills.is_empty():
				_content.text = "暂无自主性、情境意愿与同意记录。"
			else:
				var lines := PackedStringArray([
					"自主性画像：自我主张%.0f%% | 讨好倾向%.0f%% | 自我沉默%.0f%% | 心理安全%.0f%%" % [
						float(prof.get("assertiveness", 0.0))*100.0,
						float(prof.get("people_pleasing", 0.0))*100.0,
						float(prof.get("self_silencing", 0.0))*100.0,
						float(prof.get("psychological_safety", 0.0))*100.0
					]
				])
				for w in wills:
					var mot: Dictionary = w.get("motivation", {})
					lines.append("  • 对 %s [%s]: 意愿=%s | 自主动机%.2f | 受控动机%.2f" % [
						str(w.get("counterparty_id", "")),
						str(w.get("scope", "")),
						str(w.get("status", "")),
						float(mot.get("autonomous_motivation", 0.0)),
						float(mot.get("controlled_motivation", 0.0))
					])
				for c in ctxs:
					lines.append("  • 同意上下文 %s [%s v%s]: %s" % [
						str(c.get("interaction_id", "")),
						str(c.get("scope", "")),
						str(c.get("context_version", 1)),
						str(c.get("current_status", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		12: # 关系认知 (Bidirectional Perception, Meta-Perception, Discrepancy, Agreements & Boundaries)
			var pairs: Array = _relcog_data.get("pairs", [])
			var bounds: Array = _relcog_data.get("boundaries", [])
			if pairs.is_empty() and bounds.is_empty():
				_content.text = "暂无关系认知与共同约定数据。"
			else:
				var lines := PackedStringArray(["双向关系认知与约定："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var my_dir: Dictionary = p.get("direction_a_to_b", {}) if a_id == _agent_id else p.get("direction_b_to_a", {})
					var other_id := b_id if a_id == _agent_id else a_id
					var belief: Dictionary = my_dir.get("belief", {})
					var meta: Dictionary = my_dir.get("meta_perception", {})
					var disc: Dictionary = p.get("discrepancy", {})
					var ags: Array = p.get("agreements", [])
					lines.append("  • 对 %s: 认知=%s (置信%.0f%%) | 猜测对方好感%.0f%% | 认知差%.2f%s" % [
						other_id,
						str(belief.get("primary_label", "Unknown")),
						float(belief.get("confidence", 0.0)) * 100.0,
						float(meta.get("believed_target_affection", 0.0)) * 100.0,
						float(disc.get("actual_perception_gap", 0.0)),
						" [多元无知]" if bool(disc.get("pluralistic_ignorance", false)) else ""
					])
					for ag in ags:
						lines.append("    ↳ 约定[%s]: %s" % [str(ag.get("agreement_type", "")), str(ag.get("status", ""))])
				if not bounds.is_empty():
					lines.append("\n个人关系边界：")
					for bd in bounds:
						lines.append("  • 对 %s: %s (%s, 强度%.0f%%)" % [str(bd.get("target_id", "")), str(bd.get("boundary_type", "")), str(bd.get("visibility", "")), float(bd.get("severity", 0.0)) * 100.0])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		15: # 自主与同意 (Autonomy, Willingness, Boundaries & Mutual Consent)
			var prof: Dictionary = _autonomy_data.get("profile", {})
			var wills: Array = _autonomy_data.get("willingness", [])
			var ctxs: Array = _autonomy_data.get("contexts", [])
			if prof.is_empty() and wills.is_empty():
				_content.text = "暂无自主性、情境意愿与同意记录。"
			else:
				var lines := PackedStringArray([
					"自主性画像：自我主张%.0f%% | 讨好倾向%.0f%% | 自我沉默%.0f%% | 心理安全%.0f%%" % [
						float(prof.get("assertiveness", 0.0))*100.0,
						float(prof.get("people_pleasing", 0.0))*100.0,
						float(prof.get("self_silencing", 0.0))*100.0,
						float(prof.get("psychological_safety", 0.0))*100.0
					]
				])
				for w in wills:
					var mot: Dictionary = w.get("motivation", {})
					lines.append("  • 对 %s [%s]: 意愿=%s | 自主动机%.2f | 受控动机%.2f" % [
						str(w.get("counterparty_id", "")),
						str(w.get("scope", "")),
						str(w.get("status", "")),
						float(mot.get("autonomous_motivation", 0.0)),
						float(mot.get("controlled_motivation", 0.0))
					])
				for c in ctxs:
					lines.append("  • 同意上下文 %s [%s v%s]: %s" % [
						str(c.get("interaction_id", "")),
						str(c.get("scope", "")),
						str(c.get("context_version", 1)),
						str(c.get("current_status", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		13: # 追求决策 (Courtship & Romantic Decision Inspector)
			var states: Array = _courtship_data.get("states", [])
			var invs: Array = _courtship_data.get("invitations", [])
			if states.is_empty() and invs.is_empty():
				_content.text = "暂无浪漫兴趣、信号博弈与邀约决策数据。"
			else:
				var lines := PackedStringArray(["浪漫兴趣与追求状态："])
				for st in states:
					var mot: Dictionary = st.get("motivation", {})
					lines.append("  • 对 %s: 兴趣%.2f | 发展意愿%.2f | 追求[%s] | 表达[%s] | 提议[%s]" % [
						str(st.get("target_id", "")),
						float(mot.get("romantic_interest", 0.0)),
						float(mot.get("relationship_desire", 0.0)),
						str(st.get("pursuit_state", "")),
						str(st.get("expression_state", "")),
						str(st.get("proposal_state", ""))
					])
					var evals: Array = st.get("last_evaluations", [])
					var max_show := mini(3, evals.size())
					for i in range(max_show):
						var ev: Dictionary = evals[i]
						var status_str := "效用%.2f" % float(ev.get("final_utility", 0.0)) if bool(ev.get("allowed", false)) else ("禁止:" + str(ev.get("disallowed_reason", "")))
						lines.append("    ↳ 候选 %s: %s" % [str(ev.get("action", "")), status_str])
				if not invs.is_empty():
					lines.append("\n邀约记录：")
					for inv in invs:
						lines.append("  • [%s] %s (%s -> %s)" % [str(inv.get("status", "")), str(inv.get("activity", "")), str(inv.get("sender_id", "")), str(inv.get("proposed_location", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		15: # 自主与同意 (Autonomy, Willingness, Boundaries & Mutual Consent)
			var prof: Dictionary = _autonomy_data.get("profile", {})
			var wills: Array = _autonomy_data.get("willingness", [])
			var ctxs: Array = _autonomy_data.get("contexts", [])
			if prof.is_empty() and wills.is_empty():
				_content.text = "暂无自主性、情境意愿与同意记录。"
			else:
				var lines := PackedStringArray([
					"自主性画像：自我主张%.0f%% | 讨好倾向%.0f%% | 自我沉默%.0f%% | 心理安全%.0f%%" % [
						float(prof.get("assertiveness", 0.0))*100.0,
						float(prof.get("people_pleasing", 0.0))*100.0,
						float(prof.get("self_silencing", 0.0))*100.0,
						float(prof.get("psychological_safety", 0.0))*100.0
					]
				])
				for w in wills:
					var mot: Dictionary = w.get("motivation", {})
					lines.append("  • 对 %s [%s]: 意愿=%s | 自主动机%.2f | 受控动机%.2f" % [
						str(w.get("counterparty_id", "")),
						str(w.get("scope", "")),
						str(w.get("status", "")),
						float(mot.get("autonomous_motivation", 0.0)),
						float(mot.get("controlled_motivation", 0.0))
					])
				for c in ctxs:
					lines.append("  • 同意上下文 %s [%s v%s]: %s" % [
						str(c.get("interaction_id", "")),
						str(c.get("scope", "")),
						str(c.get("context_version", 1)),
						str(c.get("current_status", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		14: # 亲密心理 (Intimacy Psychology, Emotional Coupling, Dual Control & Attachment)
			var states: Array = _intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密心理与情感耦合数据。"
			else:
				var lines := PackedStringArray(["亲密心理、双重控制与依恋动态："])
				for st in states:
					var dc: Dictionary = st.get("dual_control", {})
					var att: Dictionary = st.get("attachment", {})
					var cf: Dictionary = st.get("conflict", {})
					lines.append("  • 对 %s: 情感亲密%.2f | 欲望%.2f (张力%.2f) | 依恋[%s 焦虑%.2f 回避%.2f] | 冲突[%s]" % [
						str(st.get("target_id", "")),
						float(st.get("emotional_intimacy", 0.0)),
						float(dc.get("effective_desire", 0.0)),
						float(dc.get("internal_tension", 0.0)),
						str(att.get("derived_style_label", "")),
						float(att.get("attachment_anxiety", 0.0)),
						float(att.get("attachment_avoidance", 0.0)),
						str(cf.get("current_mode", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		15: # 自主与同意 (Autonomy, Willingness, Boundaries & Mutual Consent)
			var prof: Dictionary = _autonomy_data.get("profile", {})
			var wills: Array = _autonomy_data.get("willingness", [])
			var ctxs: Array = _autonomy_data.get("contexts", [])
			if prof.is_empty() and wills.is_empty():
				_content.text = "暂无自主性、情境意愿与同意记录。"
			else:
				var lines := PackedStringArray([
					"自主性画像：自我主张%.0f%% | 讨好倾向%.0f%% | 自我沉默%.0f%% | 心理安全%.0f%%" % [
						float(prof.get("assertiveness", 0.0))*100.0,
						float(prof.get("people_pleasing", 0.0))*100.0,
						float(prof.get("self_silencing", 0.0))*100.0,
						float(prof.get("psychological_safety", 0.0))*100.0
					]
				])
				for w in wills:
					var mot: Dictionary = w.get("motivation", {})
					lines.append("  • 对 %s [%s]: 意愿=%s | 自主动机%.2f | 受控动机%.2f" % [
						str(w.get("counterparty_id", "")),
						str(w.get("scope", "")),
						str(w.get("status", "")),
						float(mot.get("autonomous_motivation", 0.0)),
						float(mot.get("controlled_motivation", 0.0))
					])
				for c in ctxs:
					lines.append("  • 同意上下文 %s [%s v%s]: %s" % [
						str(c.get("interaction_id", "")),
						str(c.get("scope", "")),
						str(c.get("context_version", 1)),
						str(c.get("current_status", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		5: # 行为背后
			var m = _psych_data.get("last_motive", null)
			if typeof(m) != TYPE_DICTIONARY:
				_content.text = "暂无最近行为决策的动机分解记录。"
			else:
				var factors: Dictionary = m.get("actual_factors", {})
				_content.text = (
					"最近选择行为：%s\n\n" % str(m.get("selected_action", "")) +
					"1. 实际决策评分因素（原始贡献）：\n" +
					"   Utility 总分: %s | 心理倾向偏置: %s | 心境效价: %s\n\n" % [str(factors.get("utility_score", 0)), str(factors.get("tendency_bias", 0)), str(factors.get("mood_valence", 0))] +
					"2. 正在体验的情绪：%s\n" % (", ".join(m.get("experienced_emotions", [])) if m.get("experienced_emotions", []).size() > 0 else "平稳") +
					"3. 意识到的动机：%s\n" % (", ".join(m.get("recognized_motives", [])) if m.get("recognized_motives", []).size() > 0 else "未显式察觉") +
					"4. 自我解释：%s\n" % str(m.get("self_explanation", "")) +
					"5. 公开表达理由：%s\n" % str(m.get("public_explanation", ""))
				)
		6: # 基础驱力 (16 Drives + Drive Conflicts)
			var db: Dictionary = _psych_data.get("drives", {})
			var dp: Dictionary = db.get("drives", {})
			var drv_map: Dictionary = dp.get("drives", {})
			if drv_map.is_empty():
				_content.text = "基础驱力系统未启用。"
			else:
				_content.text = "16 维基础驱力（当前强度 / 满足 / 挫败）：\n"
				for dname in drv_map:
					var d: Dictionary = drv_map[dname]
					_add_bar(dname, float(d.get("current", 0)), Color("#5E8068"),
						"当前%.0f%% 满足%.0f%% 挫败%.0f%%" % [float(d.get("current", 0))*100, float(d.get("satisfaction", 0))*100, float(d.get("frustration", 0))*100])
				var dconfs: Array = db.get("conflicts", [])
				if dconfs.size() > 0:
					_content.text += "\n当前驱力冲突：\n"
					for dc in dconfs:
						_content.text += "  • %s vs %s (%.0f%%): %s\n" % [str(dc.get("drive_a", "")), str(dc.get("drive_b", "")), float(dc.get("conflict_intensity", 0))*100, str(dc.get("reason", ""))]
		7: # 性心理 (Dual Control Model)
			var db: Dictionary = _psych_data.get("drives", {})
			var sp: Dictionary = db.get("sexual", {})
			if sp.is_empty() or not bool(sp.get("enabled", false)):
				_content.text = "性心理系统未启用（仅限成年居民）。"
			else:
				_content.text = "双重控制模型 (Dual Control Model)：\n"
				_add_bar("原始兴奋 RawExcitation", float(sp.get("raw_excitation", 0)), Color("#B07B84"))
				_add_bar("原始抑制 RawInhibition", float(sp.get("raw_inhibition", 0)), Color("#5A768C"))
				_add_bar("有效欲望 EffectiveDesire", float(sp.get("effective_desire", 0)), Color("#5E8068"))
				_add_bar("内部张力 InternalTension", float(sp.get("internal_tension", 0)), Color("#B09352"))
				_content.text += "\n欲望觉察 %.0f%% | 性羞耻 %.0f%% | 情感前置 %.0f%% | 安全前置 %.0f%%" % [
					float(sp.get("desire_awareness", 0))*100, float(sp.get("sexual_shame", 0))*100,
					float(sp.get("emotional_prerequisite", 0))*100, float(sp.get("safety_prerequisite", 0))*100
				]
		8: # 身份认同与择偶偏好
			var db: Dictionary = _psych_data.get("drives", {})
			var idp: Dictionary = db.get("identity", {})
			var prefs: Dictionary = db.get("preferences", {}).get("preferences", {})
			var sa: Dictionary = idp.get("sexual_attraction", {})
			var ra: Dictionary = idp.get("romantic_attraction", {})
			_content.text = (
				"性别认同：%s | 自我认同：%s | 公开表达：%s\n" % [str(idp.get("gender_identity", "")), str(idp.get("self_perceived_identity", "")), str(idp.get("public_identity", ""))] +
				"性吸引标签：%s (男%.0f%% 女%.0f%% 非二元%.0f%%)\n" % [str(idp.get("sexual_identity_label", "")), float(sa.get("male", 0))*100, float(sa.get("female", 0))*100, float(sa.get("non_binary", 0))*100] +
				"浪漫吸引标签：%s (男%.0f%% 女%.0f%% 非二元%.0f%%)\n" % [str(idp.get("romantic_identity_label", "")), float(ra.get("male", 0))*100, float(ra.get("female", 0))*100, float(ra.get("non_binary", 0))*100] +
				"身份确定度 %.0f%% | 自我接纳 %.0f%% | 公开意愿 %.0f%%\n\n" % [float(idp.get("identity_certainty", 0))*100, float(idp.get("self_acceptance", 0))*100, float(idp.get("disclosure_willingness", 0))*100] +
				"择偶偏好摘要（理想值 / 容忍度 / 重要度）：\n"
			)
			for pname in prefs:
				var pf: Dictionary = prefs[pname]
				_content.text += "  • [%s] %s: 理想%.2f ±%.2f (重要%.2f)\n" % [str(pf.get("category", "")), pname, float(pf.get("ideal", 0)), float(pf.get("tolerance", 0)), float(pf.get("importance", 0))]
		9: # 人际吸引 (7D Attraction, Familiarity, Novelty, Idealization, Salience, Approach/Avoid)
			if _attr_data.is_empty():
				_content.text = "暂无已建立的稀疏有向吸引记录（仅在接触/观察后生成）。"
			else:
				_content.text = "人际吸引概览（7 维吸引 / 显著性 / 接近-回避）：\n"
				for st in _attr_data:
					var dims: Dictionary = st.get("dimensions", {})
					var rom := float(dims.get("Romantic", {}).get("current", 0))
					var sex := float(dims.get("Sexual", {}).get("current", 0))
					var emo := float(dims.get("Emotional", {}).get("current", 0))
					var soc := float(dims.get("Social", {}).get("current", 0))
					_add_bar("→ %s (显著%.0f%%)" % [str(st.get("target_id", "")), float(st.get("salience", 0))*100], rom, Color("#B07B84"),
						"浪漫%.0f 性%.0f 情感%.0f 社交%.0f | 熟%.0f 新%.0f 理想%.0f" % [
							rom*100, sex*100, emo*100, soc*100,
							float(st.get("familiarity", 0))*100, float(st.get("novelty", 0))*100, float(st.get("idealization", 0))*100
						])
		10: # 四层认知 (Latent / Perceived / Interpreted / Expressed + Self-Deception + Psychodynamic)
			if _meta_data.is_empty():
				_content.text = "暂无四层认知数据。"
			else:
				var prof: Dictionary = _meta_data.get("profile", {})
				var pd: Dictionary = _meta_data.get("psychodynamic", {})
				var lines := PackedStringArray([
					"元认知能力：自我觉察 %.0f%% | 归因准确 %.0f%% | 认知信心 %.0f%% | 情绪颗粒度 %.0f%%" % [
						float(prof.get("self_awareness", 0))*100, float(prof.get("attribution_accuracy", 0))*100,
						float(prof.get("self_knowledge_confidence", 0))*100, float(prof.get("emotional_granularity", 0))*100
					],
					"心理动力视角 (Id/Superego/Ego)：驱力压 %.0f%% | 规范压 %.0f%% | 调节力 %.0f%% | 张力 %.0f%%\n" % [
						float(pd.get("drive_pressure", 0))*100, float(pd.get("normative_pressure", 0))*100,
						float(pd.get("regulation_capacity", 0))*100, float(pd.get("internal_tension", 0))*100
					]
				])
				var reps: Dictionary = _meta_data.get("representations", {})
				for tid in reps:
					var r: Dictionary = reps[tid]
					var lat: Dictionary = r.get("latent", {})
					var per: Dictionary = r.get("perceived", {})
					var itp: Dictionary = r.get("interpreted", {})
					var exp_map: Dictionary = r.get("expressed", {})
					lines.append("对象 [%s]:" % tid)
					lines.append("  • Latent(调试): %s (%.0f%%)" % [str(lat.get("true_source_type", "")), float(lat.get("raw_intensity", 0))*100])
					lines.append("  • Perceived: 强度%.0f%% 觉察%.0f%%" % [float(per.get("perceived_intensity", 0))*100, float(per.get("detection_confidence", 0))*100])
					lines.append("  • Interpreted: %s (并存: %s)" % [str(itp.get("primary_hypothesis", "Unknown")), ", ".join(itp.get("coexisting_motives", []))])
					lines.append("  • Expressed(对己/对象/公开): %s / %s / %s" % [
						str(exp_map.get("self", {}).get("expression_intent", "")),
						str(exp_map.get("target", {}).get("expression_intent", "")),
						str(exp_map.get("public", {}).get("expression_intent", ""))
					])
				var sds: Dictionary = _meta_data.get("self_deceptions", {})
				if not sds.is_empty():
					lines.append("\n自我欺骗/认知偏差诊断 (观察者):")
					for tid in sds:
						var sd: Dictionary = sds[tid]
						lines.append("  • %s: [%s] 偏好解释=%s (代价%.0f%%)" % [tid, str(sd.get("state", "")), str(sd.get("preferred_interpretation", "")), float(sd.get("maintenance_cost", 0))*100])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		15: # 自主与同意 (Autonomy, Willingness, Boundaries & Mutual Consent)
			var prof: Dictionary = _autonomy_data.get("profile", {})
			var wills: Array = _autonomy_data.get("willingness", [])
			var ctxs: Array = _autonomy_data.get("contexts", [])
			if prof.is_empty() and wills.is_empty():
				_content.text = "暂无自主性、情境意愿与同意记录。"
			else:
				var lines := PackedStringArray([
					"自主性画像：自我主张%.0f%% | 讨好倾向%.0f%% | 自我沉默%.0f%% | 心理安全%.0f%%" % [
						float(prof.get("assertiveness", 0.0))*100.0,
						float(prof.get("people_pleasing", 0.0))*100.0,
						float(prof.get("self_silencing", 0.0))*100.0,
						float(prof.get("psychological_safety", 0.0))*100.0
					]
				])
				for w in wills:
					var mot: Dictionary = w.get("motivation", {})
					lines.append("  • 对 %s [%s]: 意愿=%s | 自主动机%.2f | 受控动机%.2f" % [
						str(w.get("counterparty_id", "")),
						str(w.get("scope", "")),
						str(w.get("status", "")),
						float(mot.get("autonomous_motivation", 0.0)),
						float(mot.get("controlled_motivation", 0.0))
					])
				for c in ctxs:
					lines.append("  • 同意上下文 %s [%s v%s]: %s" % [
						str(c.get("interaction_id", "")),
						str(c.get("scope", "")),
						str(c.get("context_version", 1)),
						str(c.get("current_status", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		11: # 经历成长 (5-Layer Preferences, Self-Discovery, Habits, Life Milestones & Narrative)
			if _dev_data.is_empty():
				_content.text = "暂无经历学习与个人成长数据。"
			else:
				var lines := PackedStringArray(["五层偏好对比（自我认知 / 行为揭示 / 体验偏好 / 理想偏好）："])
				var prefs: Dictionary = _dev_data.get("preferences", {})
				var per: Dictionary = prefs.get("perceived", {})
				var rev: Dictionary = prefs.get("revealed", {})
				var exp_p: Dictionary = prefs.get("experienced", {})
				var idl: Dictionary = prefs.get("idealized", {})
				for attr in per:
					var p_v := float(per.get(attr, {}).get("preferred_value", 0))
					var r_v := float(rev.get(attr, {}).get("preferred_value", 0.5))
					var e_v := float(exp_p.get(attr, {}).get("preferred_value", 0.5))
					var i_v := float(idl.get(attr, {}).get("preferred_value", 0.5))
					lines.append("  • %s: 认知%.2f | 行为%.2f | 体验%.2f | 理想%.2f" % [attr, p_v, r_v, e_v, i_v])
				var disc: Array = _dev_data.get("discoveries", [])
				if disc.size() > 0:
					lines.append("\n自我发现与认知修正：")
					for d in disc:
						lines.append("  • [%s] %s: 原认知%.2f -> 体验%.2f" % [str(d.get("decision", "")), str(d.get("preference_domain", "")), float(d.get("previous_belief", 0)), float(d.get("alternative_belief", 0))])
				var nar: Array = _dev_data.get("narrative", [])
				if nar.size() > 0:
					lines.append("\n个人叙事与人生节点：")
					for nline in nar:
						lines.append("  • " + str(nline))
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		15: # 自主与同意 (Autonomy, Willingness, Boundaries & Mutual Consent)
			var prof: Dictionary = _autonomy_data.get("profile", {})
			var wills: Array = _autonomy_data.get("willingness", [])
			var ctxs: Array = _autonomy_data.get("contexts", [])
			if prof.is_empty() and wills.is_empty():
				_content.text = "暂无自主性、情境意愿与同意记录。"
			else:
				var lines := PackedStringArray([
					"自主性画像：自我主张%.0f%% | 讨好倾向%.0f%% | 自我沉默%.0f%% | 心理安全%.0f%%" % [
						float(prof.get("assertiveness", 0.0))*100.0,
						float(prof.get("people_pleasing", 0.0))*100.0,
						float(prof.get("self_silencing", 0.0))*100.0,
						float(prof.get("psychological_safety", 0.0))*100.0
					]
				])
				for w in wills:
					var mot: Dictionary = w.get("motivation", {})
					lines.append("  • 对 %s [%s]: 意愿=%s | 自主动机%.2f | 受控动机%.2f" % [
						str(w.get("counterparty_id", "")),
						str(w.get("scope", "")),
						str(w.get("status", "")),
						float(mot.get("autonomous_motivation", 0.0)),
						float(mot.get("controlled_motivation", 0.0))
					])
				for c in ctxs:
					lines.append("  • 同意上下文 %s [%s v%s]: %s" % [
						str(c.get("interaction_id", "")),
						str(c.get("scope", "")),
						str(c.get("context_version", 1)),
						str(c.get("current_status", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		12: # 关系认知 (Bidirectional Perception, Meta-Perception, Discrepancy, Agreements & Boundaries)
			var pairs: Array = _relcog_data.get("pairs", [])
			var bounds: Array = _relcog_data.get("boundaries", [])
			if pairs.is_empty() and bounds.is_empty():
				_content.text = "暂无关系认知与共同约定数据。"
			else:
				var lines := PackedStringArray(["双向关系认知与约定："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var my_dir: Dictionary = p.get("direction_a_to_b", {}) if a_id == _agent_id else p.get("direction_b_to_a", {})
					var other_id := b_id if a_id == _agent_id else a_id
					var belief: Dictionary = my_dir.get("belief", {})
					var meta: Dictionary = my_dir.get("meta_perception", {})
					var disc: Dictionary = p.get("discrepancy", {})
					var ags: Array = p.get("agreements", [])
					lines.append("  • 对 %s: 认知=%s (置信%.0f%%) | 猜测对方好感%.0f%% | 认知差%.2f%s" % [
						other_id,
						str(belief.get("primary_label", "Unknown")),
						float(belief.get("confidence", 0.0)) * 100.0,
						float(meta.get("believed_target_affection", 0.0)) * 100.0,
						float(disc.get("actual_perception_gap", 0.0)),
						" [多元无知]" if bool(disc.get("pluralistic_ignorance", false)) else ""
					])
					for ag in ags:
						lines.append("    ↳ 约定[%s]: %s" % [str(ag.get("agreement_type", "")), str(ag.get("status", ""))])
				if not bounds.is_empty():
					lines.append("\n个人关系边界：")
					for bd in bounds:
						lines.append("  • 对 %s: %s (%s, 强度%.0f%%)" % [str(bd.get("target_id", "")), str(bd.get("boundary_type", "")), str(bd.get("visibility", "")), float(bd.get("severity", 0.0)) * 100.0])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		15: # 自主与同意 (Autonomy, Willingness, Boundaries & Mutual Consent)
			var prof: Dictionary = _autonomy_data.get("profile", {})
			var wills: Array = _autonomy_data.get("willingness", [])
			var ctxs: Array = _autonomy_data.get("contexts", [])
			if prof.is_empty() and wills.is_empty():
				_content.text = "暂无自主性、情境意愿与同意记录。"
			else:
				var lines := PackedStringArray([
					"自主性画像：自我主张%.0f%% | 讨好倾向%.0f%% | 自我沉默%.0f%% | 心理安全%.0f%%" % [
						float(prof.get("assertiveness", 0.0))*100.0,
						float(prof.get("people_pleasing", 0.0))*100.0,
						float(prof.get("self_silencing", 0.0))*100.0,
						float(prof.get("psychological_safety", 0.0))*100.0
					]
				])
				for w in wills:
					var mot: Dictionary = w.get("motivation", {})
					lines.append("  • 对 %s [%s]: 意愿=%s | 自主动机%.2f | 受控动机%.2f" % [
						str(w.get("counterparty_id", "")),
						str(w.get("scope", "")),
						str(w.get("status", "")),
						float(mot.get("autonomous_motivation", 0.0)),
						float(mot.get("controlled_motivation", 0.0))
					])
				for c in ctxs:
					lines.append("  • 同意上下文 %s [%s v%s]: %s" % [
						str(c.get("interaction_id", "")),
						str(c.get("scope", "")),
						str(c.get("context_version", 1)),
						str(c.get("current_status", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		13: # 追求决策 (Courtship & Romantic Decision Inspector)
			var states: Array = _courtship_data.get("states", [])
			var invs: Array = _courtship_data.get("invitations", [])
			if states.is_empty() and invs.is_empty():
				_content.text = "暂无浪漫兴趣、信号博弈与邀约决策数据。"
			else:
				var lines := PackedStringArray(["浪漫兴趣与追求状态："])
				for st in states:
					var mot: Dictionary = st.get("motivation", {})
					lines.append("  • 对 %s: 兴趣%.2f | 发展意愿%.2f | 追求[%s] | 表达[%s] | 提议[%s]" % [
						str(st.get("target_id", "")),
						float(mot.get("romantic_interest", 0.0)),
						float(mot.get("relationship_desire", 0.0)),
						str(st.get("pursuit_state", "")),
						str(st.get("expression_state", "")),
						str(st.get("proposal_state", ""))
					])
					var evals: Array = st.get("last_evaluations", [])
					var max_show := mini(3, evals.size())
					for i in range(max_show):
						var ev: Dictionary = evals[i]
						var status_str := "效用%.2f" % float(ev.get("final_utility", 0.0)) if bool(ev.get("allowed", false)) else ("禁止:" + str(ev.get("disallowed_reason", "")))
						lines.append("    ↳ 候选 %s: %s" % [str(ev.get("action", "")), status_str])
				if not invs.is_empty():
					lines.append("\n邀约记录：")
					for inv in invs:
						lines.append("  • [%s] %s (%s -> %s)" % [str(inv.get("status", "")), str(inv.get("activity", "")), str(inv.get("sender_id", "")), str(inv.get("proposed_location", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		15: # 自主与同意 (Autonomy, Willingness, Boundaries & Mutual Consent)
			var prof: Dictionary = _autonomy_data.get("profile", {})
			var wills: Array = _autonomy_data.get("willingness", [])
			var ctxs: Array = _autonomy_data.get("contexts", [])
			if prof.is_empty() and wills.is_empty():
				_content.text = "暂无自主性、情境意愿与同意记录。"
			else:
				var lines := PackedStringArray([
					"自主性画像：自我主张%.0f%% | 讨好倾向%.0f%% | 自我沉默%.0f%% | 心理安全%.0f%%" % [
						float(prof.get("assertiveness", 0.0))*100.0,
						float(prof.get("people_pleasing", 0.0))*100.0,
						float(prof.get("self_silencing", 0.0))*100.0,
						float(prof.get("psychological_safety", 0.0))*100.0
					]
				])
				for w in wills:
					var mot: Dictionary = w.get("motivation", {})
					lines.append("  • 对 %s [%s]: 意愿=%s | 自主动机%.2f | 受控动机%.2f" % [
						str(w.get("counterparty_id", "")),
						str(w.get("scope", "")),
						str(w.get("status", "")),
						float(mot.get("autonomous_motivation", 0.0)),
						float(mot.get("controlled_motivation", 0.0))
					])
				for c in ctxs:
					lines.append("  • 同意上下文 %s [%s v%s]: %s" % [
						str(c.get("interaction_id", "")),
						str(c.get("scope", "")),
						str(c.get("context_version", 1)),
						str(c.get("current_status", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		14: # 亲密心理 (Intimacy Psychology, Emotional Coupling, Dual Control & Attachment)
			var states: Array = _intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密心理与情感耦合数据。"
			else:
				var lines := PackedStringArray(["亲密心理、双重控制与依恋动态："])
				for st in states:
					var dc: Dictionary = st.get("dual_control", {})
					var att: Dictionary = st.get("attachment", {})
					var cf: Dictionary = st.get("conflict", {})
					lines.append("  • 对 %s: 情感亲密%.2f | 欲望%.2f (张力%.2f) | 依恋[%s 焦虑%.2f 回避%.2f] | 冲突[%s]" % [
						str(st.get("target_id", "")),
						float(st.get("emotional_intimacy", 0.0)),
						float(dc.get("effective_desire", 0.0)),
						float(dc.get("internal_tension", 0.0)),
						str(att.get("derived_style_label", "")),
						float(att.get("attachment_anxiety", 0.0)),
						float(att.get("attachment_avoidance", 0.0)),
						str(cf.get("current_mode", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		15: # 自主与同意 (Autonomy, Willingness, Boundaries & Mutual Consent)
			var prof: Dictionary = _autonomy_data.get("profile", {})
			var wills: Array = _autonomy_data.get("willingness", [])
			var ctxs: Array = _autonomy_data.get("contexts", [])
			if prof.is_empty() and wills.is_empty():
				_content.text = "暂无自主性、情境意愿与同意记录。"
			else:
				var lines := PackedStringArray([
					"自主性画像：自我主张%.0f%% | 讨好倾向%.0f%% | 自我沉默%.0f%% | 心理安全%.0f%%" % [
						float(prof.get("assertiveness", 0.0))*100.0,
						float(prof.get("people_pleasing", 0.0))*100.0,
						float(prof.get("self_silencing", 0.0))*100.0,
						float(prof.get("psychological_safety", 0.0))*100.0
					]
				])
				for w in wills:
					var mot: Dictionary = w.get("motivation", {})
					lines.append("  • 对 %s [%s]: 意愿=%s | 自主动机%.2f | 受控动机%.2f" % [
						str(w.get("counterparty_id", "")),
						str(w.get("scope", "")),
						str(w.get("status", "")),
						float(mot.get("autonomous_motivation", 0.0)),
						float(mot.get("controlled_motivation", 0.0))
					])
				for c in ctxs:
					lines.append("  • 同意上下文 %s [%s v%s]: %s" % [
						str(c.get("interaction_id", "")),
						str(c.get("scope", "")),
						str(c.get("context_version", 1)),
						str(c.get("current_status", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		16: # 关系形式 (Independent Relationship Structure, Forms & 4 Timelines)
			var pairs: Array = _relcog_data.get("pairs", [])
			if pairs.is_empty():
				_content.text = "暂无亲密关系形式与四维时间线数据。"
			else:
				var lines := PackedStringArray(["关系独立维度与形式摘要："])
				for p in pairs:
					var a_id := str(p.get("agent_a", ""))
					var b_id := str(p.get("agent_b", ""))
					var other_id := b_id if a_id == _agent_id else a_id
					var ags: Array = p.get("agreements", [])
					var status := "无共同伴侣协议"
					if not ags.is_empty():
						status = str(ags[ags.size()-1].get("agreement_type", "")) + " (" + str(ags[ags.size()-1].get("status", "")) + ")"
					lines.append("  • 与 %s: 共同协议=%s | 共享事件=%d" % [other_id, status, int(p.get("shared_events", []).size())])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		17: # 多元网络 (Relationship Structure, Multi-Party Agreements & Resource Allocation)
			if _network_data.is_empty():
				_content.text = "暂无多元关系网络与排他协议数据。"
			else:
				var prof: Dictionary = _network_data.get("profile", {})
				var partners: Array = _network_data.get("partners", [])
				var ags: Array = _network_data.get("agreements", [])
				var res: Dictionary = _network_data.get("resources", {})
				var lines := PackedStringArray([
					"关系结构分类：%s | 伴侣数：%d" % [str(_network_data.get("structure_type", "Undefined")), partners.size()],
					"自由度偏好：自身浪漫自由%.0f%% | 接受伴侣自由%.0f%% | 共悦敏感%.0f%% | 公平敏感%.0f%%" % [
						float(prof.get("self_romantic_freedom", 0.0))*100.0,
						float(prof.get("partner_romantic_freedom_acceptance", 0.0))*100.0,
						float(prof.get("compersion_sensitivity", 0.0))*100.0,
						float(prof.get("fairness_sensitivity", 0.0))*100.0
					],
					"今日剩余社交时间：%.1f / %.1f 小时" % [float(res.get("remaining_hours", 0.0)), float(res.get("available_hours", 8.0))]
				])
				for ag in ags:
					lines.append("  • 协议 %s [%s v%s]: %s" % [str(ag.get("agreement_id", "")), str(ag.get("structure_type", "")), str(ag.get("version", 1)), str(ag.get("status", ""))])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)
		18: # 亲密后效 (Post-Intimacy Emotional Aftereffects, Longing & Reappraisal)
			var states: Array = _post_intimacy_data.get("states", [])
			if states.is_empty():
				_content.text = "暂无亲密经历后多时间尺度心理后效数据。"
			else:
				var lines := PackedStringArray(["亲密经历后多时间尺度心理演化："])
				for st in states:
					var cur: Dictionary = st.get("current_evaluation", {})
					var lng: Dictionary = st.get("longing", {})
					lines.append("  • 经历 %s (对 %s) [%s %s]: 快乐%.2f | 依恋激活%.2f | 疏离%.2f | 低落%.2f | 后悔%.2f | 怀旧%.2f" % [
						str(st.get("experience_id", "")),
						str(st.get("target_id", "")),
						str(st.get("evaluation_stage", "")),
						str(st.get("consolidation_status", "")),
						float(cur.get("pleasure", 0.0)),
						float(cur.get("temporary_attachment_activation", 0.0)),
						float(cur.get("desire_for_distance", 0.0)),
						float(cur.get("sadness", 0.0)),
						float(cur.get("regret", 0.0)),
						float(cur.get("nostalgia", 0.0))
					])
					lines.append("    ↳ 想念对象%.2f vs 想念经历%.2f | 重估意图=%s | 解释=%s" % [
						float(lng.get("longing_for_person", 0.0)),
						float(lng.get("longing_for_experience", 0.0)),
						str(st.get("reevaluation_intent", "")),
						str(st.get("current_interpretation", ""))
					])
				_content.text = "\n".join(lines)
		19: # 信息与秘密 (Knowledge Base, Secrets, Social Identities & Reputation)
			if _knowledge_data.is_empty():
				_content.text = "暂无个体知识库、秘密与声誉数据。"
			else:
				var bels: Array = _knowledge_data.get("beliefs", [])
				var secs: Array = _knowledge_data.get("secrets", [])
				var reps: Array = _knowledge_data.get("reputations", [])
				var lines := PackedStringArray(["个人信念 (%d) | 持有秘密 (%d) | 他人声誉评价 (%d)：" % [bels.size(), secs.size(), reps.size()]])
				for b in bels:
					lines.append("  • 命题 %s [%s]: 相信%.0f%% | 置信%.0f%% | 熟悉%.0f%%" % [
						str(b.get("proposition_id", "")),
						str(b.get("believed_predicate", "")),
						float(b.get("belief_strength", 0.5))*100.0,
						float(b.get("confidence", 0.0))*100.0,
						float(b.get("familiarity", 0.0))*100.0
					])
				for s in secs:
					lines.append("  • 秘密 %s [%s]: 负担%.0f%% | 暴露焦虑%.0f%% | 私人满足%.0f%%" % [
						str(s.get("secret_id", "")),
						str(s.get("status", "")),
						float(s.get("secrecy_burden", 0.0))*100.0,
						float(s.get("exposure_anxiety", 0.0))*100.0,
						float(s.get("private_satisfaction", 0.0))*100.0
					])
				for r in reps:
					lines.append("  • 声誉 (%s @ %s): 诚实%.2f | 可靠%.2f | 友善%.2f" % [
						str(r.get("observer_id", "")),
						str(r.get("group_id", "")),
						float(r.get("honesty", 0.5)),
						float(r.get("reliability", 0.5)),
						float(r.get("kindness", 0.5))
					])
				_content.text = "\n".join(lines)

class_name WorldWSClient
extends Node

signal connected()
signal disconnected(reason: String)
signal snapshot_received(snapshot: Dictionary)
signal time_synced(payload: Dictionary, world_time: int)
signal agents_synced(agents: Array, world_time: int)
signal action_updated(msg_type: String, payload: Dictionary, world_time: int)
signal event_received(ev: Dictionary)
signal weather_changed(weather: String)
signal speed_or_pause_changed(msg_type: String, payload: Dictionary)
signal interaction_event(msg_type: String, payload: Dictionary)
signal relationship_updated(delta: Dictionary)
signal commitment_updated(commitment: Dictionary)
signal conversation_turn(turn: Dictionary)

@export var ws_url: String = "ws://127.0.0.1:8090/ws"
@export var http_base: String = "http://127.0.0.1:8090"

var _ws := WebSocketPeer.new()
var _is_connected := false
var _last_seq: int = 0
var _reconnect_delay: float = 1.0
var _reconnect_timer: float = 0.0
var _connecting := false
var _ping_timer: float = 0.0

var connection_state: String = "Disconnected"

func _ready() -> void:
	_connect_ws()

func _connect_ws() -> void:
	_ws = WebSocketPeer.new()
	_ws.inbound_buffer_size = 4 * 1024 * 1024
	_ws.outbound_buffer_size = 1024 * 1024
	var err := _ws.connect_to_url(ws_url)
	if err != OK:
		connection_state = "Retrying"
		_connecting = false
		_schedule_reconnect()
		return
	_connecting = true
	connection_state = "Connecting"

func _schedule_reconnect() -> void:
	_reconnect_timer = _reconnect_delay
	_reconnect_delay = minf(_reconnect_delay * 2.0, 16.0)

func _process(delta: float) -> void:
	if not _is_connected and not _connecting:
		_reconnect_timer -= delta
		if _reconnect_timer <= 0.0:
			_connect_ws()
		return

	_ws.poll()
	var state := _ws.get_ready_state()

	if state == WebSocketPeer.STATE_OPEN:
		if not _is_connected:
			_is_connected = true
			_connecting = false
			_reconnect_delay = 1.0
			connection_state = "Connected"
			emit_signal("connected")

		_ping_timer += delta
		if _ping_timer >= 10.0:
			_ping_timer = 0.0
			_ws.send_text(JSON.stringify({"type": "PING"}))

		while _ws.get_available_packet_count() > 0:
			var pkt := _ws.get_packet().get_string_from_utf8()
			_handle_message(pkt)

	elif state == WebSocketPeer.STATE_CLOSED:
		if _is_connected or _connecting:
			_is_connected = false
			_connecting = false
			connection_state = "Disconnected"
			emit_signal("disconnected", "连接已断开，正在重连...")
			_schedule_reconnect()

func _handle_message(raw: String) -> void:
	var parsed = JSON.parse_string(raw)
	if typeof(parsed) != TYPE_DICTIONARY:
		return
	var msg: Dictionary = parsed
	var msg_type: String = str(msg.get("type", ""))
	var seq: int = int(msg.get("sequence", 0))
	var world_time: int = int(msg.get("worldTime", 0))
	var payload = msg.get("payload", {})

	if msg_type == "WORLD_SNAPSHOT":
		var prev_seq := _last_seq
		_last_seq = seq
		if typeof(payload) == TYPE_DICTIONARY:
			emit_signal("snapshot_received", payload)
		if prev_seq > 0 and seq > prev_seq:
			_backfill_missed_events(prev_seq)
		return

	if msg_type == "PONG":
		return

	# Filter duplicate or out-of-order events for event stream
	if msg_type == "EVENT_CREATED":
		if seq <= _last_seq and _last_seq > 0:
			return
		_last_seq = seq
		if typeof(payload) == TYPE_DICTIONARY:
			emit_signal("event_received", payload)
		return

	if seq > _last_seq:
		_last_seq = seq

	match msg_type:
		"WORLD_TIME_SYNC":
			if typeof(payload) == TYPE_DICTIONARY:
				emit_signal("time_synced", payload, world_time)
		"AGENT_STATE":
			if typeof(payload) == TYPE_ARRAY:
				emit_signal("agents_synced", payload, world_time)
		"ACTION_START", "ACTION_COMPLETE", "ACTION_CANCEL":
			if typeof(payload) == TYPE_DICTIONARY:
				emit_signal("action_updated", msg_type, payload, world_time)
		"WEATHER_CHANGED":
			if typeof(payload) == TYPE_DICTIONARY:
				emit_signal("weather_changed", str(payload.get("weather", "clear")))
		"WORLD_PAUSED", "WORLD_RESUMED", "WORLD_SPEED_CHANGED":
			if typeof(payload) == TYPE_DICTIONARY:
				emit_signal("speed_or_pause_changed", msg_type, payload)
		"INTERACTION_PROPOSED", "INTERACTION_ACCEPTED", "INTERACTION_REJECTED", "INTERACTION_STARTED", "INTERACTION_UPDATED", "INTERACTION_COMPLETED", "INTERACTION_CANCELLED":
			if typeof(payload) == TYPE_DICTIONARY:
				emit_signal("interaction_event", msg_type, payload)
		"RELATIONSHIP_UPDATED":
			if typeof(payload) == TYPE_DICTIONARY:
				emit_signal("relationship_updated", payload)
		"COMMITMENT_UPDATED":
			if typeof(payload) == TYPE_DICTIONARY:
				emit_signal("commitment_updated", payload)
		"CONVERSATION_TURN":
			if typeof(payload) == TYPE_DICTIONARY:
				emit_signal("conversation_turn", payload)

func post_control(endpoint: String, body: Dictionary = {}) -> void:
	var req := HTTPRequest.new()
	add_child(req)
	req.request_completed.connect(func(_r, _code, _h, _b): req.queue_free())
	var headers := ["Content-Type: application/json"]
	var json_body := JSON.stringify(body) if not body.is_empty() else "{}"
	req.request(http_base + endpoint, headers, HTTPClient.METHOD_POST, json_body)

func _backfill_missed_events(since_seq: int) -> void:
	fetch_json("/events?since=" + str(since_seq), func(ev_list):
		if typeof(ev_list) != TYPE_ARRAY:
			return
		for ev in ev_list:
			if typeof(ev) == TYPE_DICTIONARY:
				var eseq := int(ev.get("sequence", 0))
				if eseq > _last_seq:
					_last_seq = eseq
				emit_signal("event_created", ev)
	)

func fetch_json(endpoint: String, cb: Callable) -> void:
	fetch_json_with_error(endpoint, cb)

func fetch_json_with_error(endpoint: String, cb: Callable, err_cb: Callable = Callable()) -> void:
	var req := HTTPRequest.new()
	add_child(req)
	req.request_completed.connect(func(result: int, code: int, _h, body_bytes: PackedByteArray):
		req.queue_free()
		if result != HTTPRequest.RESULT_SUCCESS or code != 200:
			if err_cb.is_valid():
				err_cb.call("HTTP %d (result=%d) on %s" % [code, result, endpoint])
			return
		var parsed = JSON.parse_string(body_bytes.get_string_from_utf8())
		if parsed == null:
			if err_cb.is_valid():
				err_cb.call("Invalid JSON from %s" % endpoint)
			return
		cb.call(parsed)
	)
	var err := req.request(http_base + endpoint)
	if err != OK:
		req.queue_free()
		if err_cb.is_valid():
			err_cb.call("Request failed (%d) on %s" % [err, endpoint])

import Foundation
import UIKit
import SimulationCore

@MainActor
final class EngineService: ObservableObject {
    @Published var worlds: [WorldSummary] = []
    @Published var templates: [WorldTemplateItem] = []
    @Published var agentLibrary: [CharacterTemplateItem] = []
    @Published var agentPresets: [AgentPresetItem] = []
    @Published var parameterSchema: [ParameterMetadataItem] = []
    @Published var selectedAgentsForNewWorld: [CharacterTemplateItem] = []

    // Active world session state
    @Published var activeWorldID: String?
    @Published var worldState: WorldStateDetail?
    @Published var activeAgents: [AgentSummary] = []
    @Published var activeEvents: [WorldEventItem] = []
    @Published var mapLayout: MapLayoutItem?
    @Published var agentObservations: [AgentObservationItem] = []
    @Published var locationDetails: [LocationDetailItem] = []
    @Published var timelineEvents: [WorldEventItem] = []
    @Published var dailyChronicle: DailyChronicleItem?
    @Published var activeJob: SchedulerJobResult?
    @Published var isComputing: Bool = false
    @Published var lastError: String = ""
    @Published var backgroundStrategy: String = "manual" // manual | auto_catchup
    @Published var archivedWorldIDs: Set<String> = []

    private var manager: MobileMicrocosmManager?
    private var activeSession: MobileSession?
    private var activeJobID: String?
    private let engineQueue = DispatchQueue(label: "com.betweenmountains.microcosm.engine", qos: .userInitiated)
    private let defaults = UserDefaults.standard
    private let kArchivedKey = "microcosm_archived_worlds"
    private let kBgStrategyKey = "microcosm_bg_strategy"

    private var configRootPath: String {
        Bundle.main.resourcePath ?? "."
    }

    private var dataRootPath: String {
        let base = FileManager.default.urls(for: .applicationSupportDirectory, in: .userDomainMask).first
            ?? FileManager.default.temporaryDirectory
        return base.appendingPathComponent("MicrocosmData", isDirectory: true).path
    }

    init() {
        if let arr = defaults.stringArray(forKey: kArchivedKey) {
            archivedWorldIDs = Set(arr)
        }
        backgroundStrategy = defaults.string(forKey: kBgStrategyKey) ?? "manual"
    }

    func bootstrap() {
        Task {
            do {
                let mgr = try await onQueue {
                    var err: NSError?
                    let m = MobileNewMicrocosmManager(self.configRootPath, self.dataRootPath, &err)
                    if let err { throw err }
                    guard let m else {
                        throw NSError(domain: "Microcosm", code: 1, userInfo: [NSLocalizedDescriptionKey: "Failed to initialize MicrocosmManager"])
                    }
                    return m
                }
                self.manager = mgr
                await refreshAll()
            } catch {
                self.lastError = error.localizedDescription
            }
        }
    }

    func refreshAll() async {
        guard let mgr = manager else { return }
        do {
            let (worldsRaw, templatesRaw, agentsRaw) = try await onQueue { () -> (String, String, String) in
                var e1: NSError?
                let w = mgr.listWorldsJSON(&e1)
                if let e1 { throw e1 }
                var e2: NSError?
                let t = mgr.listTemplatesJSON(&e2)
                if let e2 { throw e2 }
                var e3: NSError?
                let a = mgr.listAgentLibraryJSON("", error: &e3)
                if let e3 { throw e3 }
                return (w, t, a)
            }
            let dec = JSONDecoder()
            self.worlds = try dec.decode([WorldSummary].self, from: Data(worldsRaw.utf8))
            self.templates = try dec.decode([WorldTemplateItem].self, from: Data(templatesRaw.utf8))
            self.agentLibrary = try dec.decode([CharacterTemplateItem].self, from: Data(agentsRaw.utf8))
            if self.agentPresets.isEmpty {
                let (prRaw, scRaw) = try await onQueue { () -> (String, String) in
                    var e1: NSError?
                    let pr = mgr.listAgentPresetsJSON(&e1)
                    if let e1 { throw e1 }
                    var e2: NSError?
                    let sc = mgr.getAgentSchemaJSON(&e2)
                    if let e2 { throw e2 }
                    return (pr, sc)
                }
                self.agentPresets = try dec.decode([AgentPresetItem].self, from: Data(prRaw.utf8))
                self.parameterSchema = try dec.decode([ParameterMetadataItem].self, from: Data(scRaw.utf8))
            }
        } catch {
            self.lastError = error.localizedDescription
        }
    }

    func generateRandomAgents(templateID: String = "village", count: Int = 6, seed: Int64) {
        generateAgentBatch(count: count, minAge: 20, maxAge: 42, presetID: "balanced", diversity: 0.20, seed: seed)
    }

    func generateAgentBatch(count: Int, minAge: Int, maxAge: Int, presetID: String, diversity: Double, seed: Int64) {
        guard let mgr = manager else { return }
        let payload: [String: Any] = [
            "count": count,
            "min_age": minAge,
            "max_age": maxAge,
            "preset_id": presetID,
            "diversity": diversity,
            "seed": seed,
        ]
        Task {
            do {
                let data = try JSONSerialization.data(withJSONObject: payload)
                guard let reqStr = String(data: data, encoding: .utf8) else { return }
                let raw = try await onQueue {
                    var err: NSError?
                    let res = mgr.generateAgentBatchJSON(reqStr, error: &err)
                    if let err { throw err }
                    return res
                }
                let batch = try JSONDecoder().decode([CharacterTemplateItem].self, from: Data(raw.utf8))
                for p in batch {
                    _ = await saveAgentProfile(p)
                }
                await refreshAll()
            } catch {
                self.lastError = error.localizedDescription
            }
        }
    }

    func saveAgentProfile(_ profile: CharacterTemplateItem) async -> Bool {
        guard let mgr = manager else { return false }
        do {
            let data = try JSONEncoder().encode(profile)
            guard let jsonStr = String(data: data, encoding: .utf8) else { return false }
            _ = try await onQueue {
                var err: NSError?
                let r = mgr.saveAgentProfileJSON(jsonStr, error: &err)
                if let err { throw err }
                return r
            }
            await refreshAll()
            return true
        } catch {
            self.lastError = error.localizedDescription
            return false
        }
    }

    func cloneAgentProfile(srcID: String, newName: String) {
        guard let mgr = manager else { return }
        let newID = "\(srcID)_copy_\(Int(Date().timeIntervalSince1970) % 100000)"
        Task {
            do {
                _ = try await onQueue {
                    var err: NSError?
                    let r = mgr.cloneAgentProfile(srcID, newID: newID, newName: newName, error: &err)
                    if let err { throw err }
                    return r
                }
                await refreshAll()
            } catch {
                self.lastError = error.localizedDescription
            }
        }
    }

    func deleteAgentProfile(id: String) {
        guard let mgr = manager else { return }
        Task {
            do {
                try await onQueue { try mgr.deleteAgentProfile(id) }
                selectedAgentsForNewWorld.removeAll(where: { $0.id == id })
                await refreshAll()
            } catch {
                self.lastError = error.localizedDescription
            }
        }
    }

    func addAgentToActiveWorld(profileID: String) async -> Bool {
        guard let mgr = manager, let wid = activeWorldID else { return false }
        do {
            let payload = try JSONSerialization.data(withJSONObject: ["profile_id": profileID])
            guard let jsonStr = String(data: payload, encoding: .utf8) else { return false }
            _ = try await onQueue {
                var err: NSError?
                let r = mgr.addAgent(toWorldJSON: wid, requestJSON: jsonStr, error: &err)
                if let err { throw err }
                return r
            }
            await refreshActiveWorldDetails()
            await refreshAll()
            return true
        } catch {
            self.lastError = error.localizedDescription
            return false
        }
    }

    func addInlineAgentToActiveWorld(_ profile: CharacterTemplateItem) async -> Bool {
        guard let mgr = manager, let wid = activeWorldID else { return false }
        do {
            let wrapper = ["profile": profile]
            let payload = try JSONEncoder().encode(wrapper)
            guard let jsonStr = String(data: payload, encoding: .utf8) else { return false }
            _ = try await onQueue {
                var err: NSError?
                let r = mgr.addAgent(toWorldJSON: wid, requestJSON: jsonStr, error: &err)
                if let err { throw err }
                return r
            }
            await refreshActiveWorldDetails()
            await refreshAll()
            return true
        } catch {
            self.lastError = error.localizedDescription
            return false
        }
    }

    func generateAndAddAgentToActiveWorld(saveToLibrary: Bool = false) async -> Bool {
        guard let mgr = manager, let wid = activeWorldID else { return false }
        do {
            let payload = try JSONSerialization.data(withJSONObject: ["save_to_library": saveToLibrary])
            guard let jsonStr = String(data: payload, encoding: .utf8) else { return false }
            _ = try await onQueue {
                var err: NSError?
                let r = mgr.generateAndAddAgent(toWorldJSON: wid, reqJSON: jsonStr, error: &err)
                if let err { throw err }
                return r
            }
            await refreshActiveWorldDetails()
            await refreshAll()
            return true
        } catch {
            self.lastError = error.localizedDescription
            return false
        }
    }

    func removeAgentFromActiveWorld(agentID: String) async -> Bool {
        guard let mgr = manager, let wid = activeWorldID else { return false }
        do {
            _ = try await onQueue {
                var err: NSError?
                let r = mgr.removeAgent(fromWorld: wid, agentID: agentID, error: &err)
                if let err { throw err }
                return r
            }
            await refreshActiveWorldDetails()
            await refreshAll()
            return true
        } catch {
            self.lastError = error.localizedDescription
            return false
        }
    }

    func exportAgent(id: String, format: String) async -> String? {
        guard let mgr = manager else { return nil }
        do {
            return try await onQueue {
                var err: NSError?
                let r = mgr.exportAgentData(id, format: format, error: &err)
                if let err { throw err }
                return r
            }
        } catch {
            self.lastError = error.localizedDescription
            return nil
        }
    }

    func importAgents(raw: String, format: String) async -> Bool {
        guard let mgr = manager else { return false }
        do {
            _ = try await onQueue {
                var err: NSError?
                let r = mgr.importAgentsData(raw, format: format, error: &err)
                if let err { throw err }
                return r
            }
            await refreshAll()
            return true
        } catch {
            self.lastError = error.localizedDescription
            return false
        }
    }

    func createWorld(payload: [String: Any]) async -> Bool {
        guard let mgr = manager else { return false }
        do {
            let data = try JSONSerialization.data(withJSONObject: payload)
            guard let jsonStr = String(data: data, encoding: .utf8) else { return false }
            _ = try await onQueue {
                var err: NSError?
                let res = mgr.createWorldJSON(jsonStr, error: &err)
                if let err { throw err }
                return res
            }
            await refreshAll()
            return true
        } catch {
            self.lastError = error.localizedDescription
            return false
        }
    }

    func openWorld(worldID: String) async {
        guard let mgr = manager else { return }
        do {
            if let prev = activeWorldID, prev != worldID {
                try await onQueue {
                    try? self.activeSession?.saveManualCheckpoint()
                    try? mgr.closeWorld(byID: prev)
                }
            }
            let sess = try await onQueue {
                try mgr.openWorldSession(worldID)
            }
            self.activeSession = sess
            self.activeWorldID = worldID
            await refreshActiveWorldDetails()
            await refreshAll()
        } catch {
            self.lastError = error.localizedDescription
        }
    }

    func refreshActiveWorldDetails() async {
        guard let sess = activeSession else { return }
        do {
            let (wsRaw, agRaw, evRaw) = try await onQueue { () -> (String, String, String) in
                var e1: NSError?
                let ws = sess.getWorldStateJSON(&e1)
                if let e1 { throw e1 }
                var e2: NSError?
                let ag = sess.getAgentsJSON(&e2)
                if let e2 { throw e2 }
                var e3: NSError?
                let ev = sess.getEventsJSON(30, error: &e3)
                if let e3 { throw e3 }
                return (ws, ag, ev)
            }
            let dec = JSONDecoder()
            self.worldState = try dec.decode(WorldStateDetail.self, from: Data(wsRaw.utf8))
            self.activeAgents = try dec.decode([AgentSummary].self, from: Data(agRaw.utf8))
            self.activeEvents = try dec.decode([WorldEventItem].self, from: Data(evRaw.utf8))
            await refreshObservationData()
        } catch {
            self.lastError = error.localizedDescription
        }
    }

    func advanceActiveWorld(seconds: Int64) {
        guard let sess = activeSession, !isComputing else { return }
        isComputing = true
        lastError = ""
        let c = currentDeviceConstraints()
        Task {
            do {
                let jobID = try await onQueue {
                    var err: NSError?
                    let id = sess.submitJob("Manual", targetSimSeconds: seconds, error: &err)
                    if let err { throw err }
                    return id
                }
                self.activeJobID = jobID
                let resRaw = try await onQueue {
                    var err: NSError?
                    let raw = sess.runJob(jobID, batteryLevel: c.battery, lowPower: c.lowPower, thermalState: c.thermal, memoryPressure: c.memory, error: &err)
                    if let err { throw err }
                    return raw
                }
                if let data = resRaw.data(using: .utf8) {
                    self.activeJob = try? JSONDecoder().decode(SchedulerJobResult.self, from: data)
                }
                self.isComputing = false
                self.activeJobID = nil
                await refreshActiveWorldDetails()
                await refreshAll()
            } catch {
                self.isComputing = false
                self.activeJobID = nil
                self.lastError = error.localizedDescription
                await refreshActiveWorldDetails()
            }
        }
    }

    func runOfflineCatchUp() {
        guard let sess = activeSession, !isComputing else { return }
        isComputing = true
        lastError = ""
        let nowUnix = Int64(Date().timeIntervalSince1970)
        let c = currentDeviceConstraints()
        Task {
            do {
                let resRaw = try await onQueue {
                    var err: NSError?
                    let raw = sess.runCatchUp(nowUnix, batteryLevel: c.battery, lowPower: c.lowPower, thermalState: c.thermal, memoryPressure: c.memory, error: &err)
                    if let err { throw err }
                    return raw
                }
                if let data = resRaw.data(using: .utf8), resRaw != "{}" {
                    self.activeJob = try? JSONDecoder().decode(SchedulerJobResult.self, from: data)
                }
                self.isComputing = false
                await refreshActiveWorldDetails()
                await refreshAll()
            } catch {
                self.isComputing = false
                self.lastError = error.localizedDescription
            }
        }
    }

    func cancelActiveTask() {
        guard let sess = activeSession, let jobID = activeJobID else { return }
        Task {
            try? await onQueue {
                try sess.cancelJob(jobID)
            }
            self.isComputing = false
        }
    }

    func togglePause() {
        guard let sess = activeSession, let ws = worldState else { return }
        Task {
            do {
                try await onQueue {
                    if ws.paused {
                        try sess.resumeWorld()
                    } else {
                        try sess.pauseWorld()
                    }
                }
                await refreshActiveWorldDetails()
            } catch {
                self.lastError = error.localizedDescription
            }
        }
    }

    func setTimeScale(_ scale: Double) {
        guard let sess = activeSession else { return }
        Task {
            try? await onQueue { try sess.setTimeScale(scale) }
            await refreshActiveWorldDetails()
        }
    }

    func saveCheckpoint() {
        guard let sess = activeSession else { return }
        Task {
            do {
                try await onQueue { try sess.saveManualCheckpoint() }
                await refreshActiveWorldDetails()
            } catch {
                self.lastError = error.localizedDescription
            }
        }
    }

    func renameWorld(worldID: String, newName: String) {
        guard let mgr = manager else { return }
        Task {
            try? await onQueue { try mgr.renameWorld(worldID, newName: newName) }
            await refreshAll()
            if activeWorldID == worldID {
                await refreshActiveWorldDetails()
            }
        }
    }

    func cloneWorld(srcID: String, newName: String) {
        guard let mgr = manager else { return }
        let newID = "\(srcID)_copy_\(Int(Date().timeIntervalSince1970) % 100000)"
        Task {
            do {
                _ = try await onQueue {
                    var err: NSError?
                    let res = mgr.cloneWorld(srcID, newWorldID: newID, newName: newName, error: &err)
                    if let err { throw err }
                    return res
                }
                await refreshAll()
            } catch {
                self.lastError = error.localizedDescription
            }
        }
    }

    func toggleArchive(worldID: String) {
        if archivedWorldIDs.contains(worldID) {
            archivedWorldIDs.remove(worldID)
        } else {
            archivedWorldIDs.insert(worldID)
        }
        defaults.set(Array(archivedWorldIDs), forKey: kArchivedKey)
    }

    func deleteWorld(worldID: String) {
        guard let mgr = manager else { return }
        Task {
            do {
                if activeWorldID == worldID {
                    activeWorldID = nil
                    activeSession = nil
                    worldState = nil
                }
                try await onQueue { try mgr.deleteWorld(worldID) }
                archivedWorldIDs.remove(worldID)
                defaults.set(Array(archivedWorldIDs), forKey: kArchivedKey)
                await refreshAll()
            } catch {
                self.lastError = error.localizedDescription
            }
        }
    }

    func cloneTemplate(srcID: String, newName: String) {
        guard let mgr = manager else { return }
        let newID = "\(srcID)_custom_\(Int(Date().timeIntervalSince1970) % 100000)"
        Task {
            do {
                _ = try await onQueue {
                    var err: NSError?
                    let res = mgr.cloneTemplate(srcID, newID: newID, newName: newName, error: &err)
                    if let err { throw err }
                    return res
                }
                await refreshAll()
            } catch {
                self.lastError = error.localizedDescription
            }
        }
    }

    func createBlankTemplate(name: String) async -> WorldTemplateItem? {
        guard let mgr = manager else { return nil }
        let id = "custom_\(Int(Date().timeIntervalSince1970) % 100000)"
        do {
            let raw = try await onQueue {
                var err: NSError?
                let r = mgr.createBlankTemplateJSON(id, name: name, error: &err)
                if let err { throw err }
                return r
            }
            let item = try JSONDecoder().decode(WorldTemplateItem.self, from: Data(raw.utf8))
            await refreshAll()
            return item
        } catch {
            self.lastError = error.localizedDescription
            return nil
        }
    }

    func saveCustomTemplate(_ tmpl: WorldTemplateItem) async -> Bool {
        guard let mgr = manager else { return false }
        do {
            let data = try JSONEncoder().encode(tmpl)
            guard let jsonStr = String(data: data, encoding: .utf8) else { return false }
            _ = try await onQueue {
                var err: NSError?
                let r = mgr.saveCustomTemplateJSON(jsonStr, error: &err)
                if let err { throw err }
                return r
            }
            await refreshAll()
            return true
        } catch {
            self.lastError = error.localizedDescription
            return false
        }
    }

    func renameCustomTemplate(id: String, newName: String) {
        guard let mgr = manager else { return }
        Task {
            try? await onQueue { try mgr.renameCustomTemplate(id, newName: newName) }
            await refreshAll()
        }
    }

    func deleteCustomTemplate(id: String) {
        guard let mgr = manager else { return }
        Task {
            do {
                try await onQueue { try mgr.deleteCustomTemplate(id) }
                await refreshAll()
            } catch {
                self.lastError = error.localizedDescription
            }
        }
    }

    func validateTemplate(_ tmpl: WorldTemplateItem) async -> ValidationReportItem? {
        guard let mgr = manager else { return nil }
        do {
            let data = try JSONEncoder().encode(tmpl)
            guard let jsonStr = String(data: data, encoding: .utf8) else { return nil }
            let raw = try await onQueue {
                var err: NSError?
                let r = mgr.validateTemplateJSON(jsonStr, error: &err)
                if let err { throw err }
                return r
            }
            return try JSONDecoder().decode(ValidationReportItem.self, from: Data(raw.utf8))
        } catch {
            self.lastError = error.localizedDescription
            return nil
        }
    }

    func exportTemplate(id: String, format: String) async -> String? {
        guard let mgr = manager else { return nil }
        do {
            return try await onQueue {
                var err: NSError?
                let r = mgr.exportTemplateData(id, format: format, error: &err)
                if let err { throw err }
                return r
            }
        } catch {
            self.lastError = error.localizedDescription
            return nil
        }
    }

    func importTemplate(raw: String, format: String) async -> Bool {
        guard let mgr = manager else { return false }
        do {
            _ = try await onQueue {
                var err: NSError?
                let r = mgr.importTemplateData(raw, format: format, error: &err)
                if let err { throw err }
                return r
            }
            await refreshAll()
            return true
        } catch {
            self.lastError = error.localizedDescription
            return false
        }
    }

    func trialRunTemplate(_ tmpl: WorldTemplateItem, seed: Int64 = 20261224) async -> TrialRunResultItem? {
        guard let mgr = manager else { return nil }
        do {
            let data = try JSONEncoder().encode(tmpl)
            guard let jsonStr = String(data: data, encoding: .utf8) else { return nil }
            let raw = try await onQueue {
                var err: NSError?
                let r = mgr.trialRunTemplateJSON(jsonStr, seed: seed, error: &err)
                if let err { throw err }
                return r
            }
            return try JSONDecoder().decode(TrialRunResultItem.self, from: Data(raw.utf8))
        } catch {
            self.lastError = error.localizedDescription
            return nil
        }
    }

    func setBackgroundStrategy(_ strategy: String) {
        backgroundStrategy = strategy
        defaults.set(strategy, forKey: kBgStrategyKey)
    }

    func handleDidEnterBackground() {
        guard let sess = activeSession else { return }
        var bgTask: UIBackgroundTaskIdentifier = .invalid
        bgTask = UIApplication.shared.beginBackgroundTask(withName: "MicrocosmCheckpoint") {
            UIApplication.shared.endBackgroundTask(bgTask)
            bgTask = .invalid
        }
        engineQueue.async {
            try? sess.saveManualCheckpoint()
            DispatchQueue.main.async {
                if bgTask != .invalid {
                    UIApplication.shared.endBackgroundTask(bgTask)
                    bgTask = .invalid
                }
            }
        }
    }

    func handleDidBecomeActive() {
        if backgroundStrategy == "auto_catchup", activeSession != nil, worldState?.paused == false {
            runOfflineCatchUp()
        }
    }

    private func currentDeviceConstraints() -> (battery: Double, lowPower: Bool, thermal: String, memory: String) {
        UIDevice.current.isBatteryMonitoringEnabled = true
        let bat = Double(UIDevice.current.batteryLevel)
        let lowPower = ProcessInfo.processInfo.isLowPowerModeEnabled
        let thermal: String
        switch ProcessInfo.processInfo.thermalState {
        case .nominal: thermal = "nominal"
        case .fair: thermal = "fair"
        case .serious: thermal = "serious"
        case .critical: thermal = "critical"
        @unknown default: thermal = "nominal"
        }
        return (bat, lowPower, thermal, "normal")
    }

    func refreshObservationData() async {
        guard let sess = activeSession else { return }
        do {
            let (mapRaw, obsRaw, locRaw) = try await onQueue { () -> (String, String, String) in
                var e1: NSError?
                let m = sess.getMapLayoutJSON(&e1)
                if let e1 { throw e1 }
                var e2: NSError?
                let o = sess.getAgentsObservationJSON(&e2)
                if let e2 { throw e2 }
                var e3: NSError?
                let l = sess.getLocationDetailsJSON(&e3)
                if let e3 { throw e3 }
                return (m, o, l)
            }
            let dec = JSONDecoder()
            self.mapLayout = try dec.decode(MapLayoutItem.self, from: Data(mapRaw.utf8))
            self.agentObservations = try dec.decode([AgentObservationItem].self, from: Data(obsRaw.utf8))
            self.locationDetails = try dec.decode([LocationDetailItem].self, from: Data(locRaw.utf8))
            if let day = self.worldState?.day {
                await loadChronicle(day: day)
            }
            await loadTimelineEvents(offset: 0, limit: 40, actor: "", location: "", category: "all")
        } catch {
            self.lastError = error.localizedDescription
        }
    }

    func loadTimelineEvents(offset: Int, limit: Int, actor: String, location: String, category: String) async {
        guard let sess = activeSession else { return }
        do {
            let raw = try await onQueue {
                var err: NSError?
                let r = sess.getEventsPaginatedJSON(offset, limit: limit, actorFilter: actor, locationFilter: location, categoryFilter: category, error: &err)
                if let err { throw err }
                return r
            }
            let list = (try? JSONDecoder().decode([WorldEventItem].self, from: Data(raw.utf8))) ?? []
            if offset == 0 {
                self.timelineEvents = list
            } else {
                self.timelineEvents.append(contentsOf: list)
            }
        } catch {
            self.lastError = error.localizedDescription
        }
    }

    func loadChronicle(day: Int) async {
        guard let sess = activeSession else { return }
        do {
            let raw = try await onQueue {
                var err: NSError?
                let r = sess.getDailyChronicleJSON(day, error: &err)
                if let err { throw err }
                return r
            }
            self.dailyChronicle = try JSONDecoder().decode(DailyChronicleItem.self, from: Data(raw.utf8))
        } catch {
            self.lastError = error.localizedDescription
        }
    }

    func fetchAgentInspectorJSON(agentID: String) async -> [String: Any]? {
        guard let sess = activeSession else { return nil }
        do {
            let raw = try await onQueue {
                var err: NSError?
                let r = sess.getAgentInspectorJSON(agentID, error: &err)
                if let err { throw err }
                return r
            }
            return (try? JSONSerialization.jsonObject(with: Data(raw.utf8))) as? [String: Any]
        } catch {
            self.lastError = error.localizedDescription
            return nil
        }
    }

    func fetchSocialNetworkJSON(layer: String, minThreshold: Double) async -> [String: Any]? {
        guard let sess = activeSession else { return nil }
        do {
            let raw = try await onQueue {
                var err: NSError?
                let r = sess.getSocialNetworkJSON(layer, minThreshold: minThreshold, error: &err)
                if let err { throw err }
                return r
            }
            return (try? JSONSerialization.jsonObject(with: Data(raw.utf8))) as? [String: Any]
        } catch {
            self.lastError = error.localizedDescription
            return nil
        }
    }

    func fetchDyadicComparisonJSON(agentA: String, agentB: String) async -> [String: Any]? {
        guard let sess = activeSession else { return nil }
        do {
            let raw = try await onQueue {
                var err: NSError?
                let r = sess.getDyadicComparisonJSON(agentA, agentB: agentB, error: &err)
                if let err { throw err }
                return r
            }
            return (try? JSONSerialization.jsonObject(with: Data(raw.utf8))) as? [String: Any]
        } catch {
            self.lastError = error.localizedDescription
            return nil
        }
    }

    private func onQueue<T>(_ block: @escaping () throws -> T) async throws -> T {
        try await withCheckedThrowingContinuation { cont in
            engineQueue.async {
                do {
                    cont.resume(returning: try block())
                } catch {
                    cont.resume(throwing: error)
                }
            }
        }
    }
}

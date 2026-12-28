import Foundation
import UIKit
import SimulationCore

struct WorldStateSummary: Decodable {
    let world_id: String
    let world_name: String
    let day: Int
    let date: String
    let time: String
    let world_seconds: Int64
    let season: String
    let phase: String
    let weather: String
    let population: Int
    let event_seq: Int64
    let steps_run: Int64
    let db_size_bytes: Int64
    let paused: Bool
    let time_scale: Double
}

struct MemoryStatsSummary: Decodable {
    let heap_alloc_bytes: UInt64
    let heap_sys_bytes: UInt64
    let sys_bytes: UInt64
    let num_gc: UInt32
    let goroutines: Int
    let db_size_bytes: Int64
}

@MainActor
final class SimulationViewModel: ObservableObject {
    @Published var worldTimeText: String = "未初始化"
    @Published var population: Int = 0
    @Published var eventCount: Int64 = 0
    @Published var progress: Double = 0.0
    @Published var isRunning: Bool = false
    @Published var isWorldOpen: Bool = false
    @Published var elapsedMs: Double = 0.0
    @Published var realtimeFactor: Double = 0.0
    @Published var memoryText: String = "Heap: - | Sys: - | DB: -"
    @Published var snapshotStatus: String = "尚未保存/恢复"
    @Published var lastError: String = ""
    @Published var logLines: [String] = []
    @Published var engineVersion: String = MobileEngineVersion()

    private var session: MobileSession?
    private var activeJobID: String?
    private var cancelRequested = false
    private let simQueue = DispatchQueue(label: "com.betweenmountains.simulationprobe.engine", qos: .userInitiated)

    // Offline catch-up tracking (M0.7 T04)
    private let defaults = UserDefaults.standard
    private let kLastRealUnix = "bm_last_real_unix"
    private let kLastWorldSec = "bm_last_world_sec"
    private let kCatchupScale = "bm_catchup_scale"
    private let kSimPaused = "bm_sim_paused"
    private let maxCatchupSimSeconds: Int64 = 7 * 86400 // Bounded catch-up cap (7 days)

    private var configRootPath: String {
        Bundle.main.resourcePath ?? "."
    }

    private var dataRootPath: String {
        let base = FileManager.default.urls(for: .applicationSupportDirectory, in: .userDomainMask).first
            ?? FileManager.default.temporaryDirectory
        return base.appendingPathComponent("SimulationProbeData", isDirectory: true).path
    }

    private func appendLog(_ msg: String) {
        let ts = ISO8601DateFormatter().string(from: Date())
        logLines.append("[\(ts)] \(msg)")
        if logLines.count > 120 {
            logLines.removeFirst(logLines.count - 120)
        }
    }

    func copyLogsToPasteboard() {
        let text = ([lastError.isEmpty ? nil : "LAST_ERROR: \(lastError)"].compactMap { $0 } + logLines).joined(separator: "\n")
        UIPasteboard.general.string = text
        appendLog("已复制日志到剪贴板")
    }

    func initializeWorld() {
        runAsync("初始化世界") {
            let sess = self.session ?? MobileNewSession()!
            self.session = sess
            if self.isWorldOpen {
                try? sess.closeWorld()
            }
            try sess.openWorld(self.configRootPath, dataRoot: self.dataRootPath)
            await MainActor.run {
                self.isWorldOpen = true
                self.defaults.set(false, forKey: self.kSimPaused)
                self.snapshotStatus = "世界已初始化 (dataRoot: SimulationProbeData)"
                self.appendLog("世界初始化成功")
            }
            try await self.refreshStats(sess: sess)
        }
    }

    func simulate(seconds: Int64, label: String) {
        guard !isRunning else { return }
        guard let sess = session, isWorldOpen else {
            lastError = "请先初始化或恢复世界"
            return
        }
        cancelRequested = false
        isRunning = true
        progress = 0.0

        let chunkSec: Int64 = min(3600, max(60, seconds))
        let totalChunks = max(1, Int((seconds + chunkSec - 1) / chunkSec))

        Task.detached(priority: .userInitiated) { [weak self] in
            guard let self else { return }
            let start = CFAbsoluteTimeGetCurrent()
            var completedSec: Int64 = 0

            do {
                for idx in 0..<totalChunks {
                    let shouldCancel = await MainActor.run { self.cancelRequested }
                    if shouldCancel {
                        await MainActor.run {
                            self.appendLog("\(label) 已安全取消 (已完成 \(completedSec)s)")
                            self.isRunning = false
                        }
                        try await self.refreshStats(sess: sess)
                        return
                    }
                    let step = min(chunkSec, seconds - completedSec)
                    try await self.runOnSimQueue {
                        try sess.stepSimulation(step)
                    }
                    completedSec += step
                    let frac = Double(idx + 1) / Double(totalChunks)
                    await MainActor.run {
                        self.progress = frac
                    }
                }
                let elapsed = (CFAbsoluteTimeGetCurrent() - start) * 1000.0
                let rtf = elapsed > 0 ? (Double(completedSec) / (elapsed / 1000.0)) : 0
                await MainActor.run {
                    self.elapsedMs = elapsed
                    self.realtimeFactor = rtf
                    self.defaults.set(Date().timeIntervalSince1970, forKey: self.kLastRealUnix)
                    self.appendLog("\(label) 完成: \(completedSec)s, 耗时 \(String(format: "%.1f", elapsed))ms, 倍率 \(String(format: "%.1f", rtf))x")
                    self.isRunning = false
                }
                try await self.refreshStats(sess: sess)
            } catch {
                await MainActor.run {
                    self.lastError = error.localizedDescription
                    self.appendLog("仿真失败: \(error.localizedDescription)")
                    self.isRunning = false
                }
            }
        }
    }

    func cancelSimulation() {
        cancelRequested = true
    }

    func saveCheckpoint() {
        runAsync("保存快照") {
            guard let sess = self.session, self.isWorldOpen else {
                throw NSError(domain: "SimProbe", code: 3, userInfo: [NSLocalizedDescriptionKey: "世界未打开"])
            }
            let t0 = CFAbsoluteTimeGetCurrent()
            try await self.runOnSimQueue {
                try sess.saveCheckpoint()
            }
            let ms = (CFAbsoluteTimeGetCurrent() - t0) * 1000.0
            await MainActor.run {
                self.defaults.set(Date().timeIntervalSince1970, forKey: self.kLastRealUnix)
                self.snapshotStatus = "快照保存成功 (\(String(format: "%.1f", ms))ms)"
                self.appendLog(self.snapshotStatus)
            }
            try await self.refreshStats(sess: sess)
        }
    }

    func closeEngine() {
        runAsync("关闭引擎") {
            guard let sess = self.session else { return }
            try await self.runOnSimQueue {
                try sess.closeWorld()
            }
            await MainActor.run {
                self.isWorldOpen = false
                self.snapshotStatus = "引擎与 SQLite 已关闭"
                self.appendLog(self.snapshotStatus)
            }
        }
    }

    func restoreWorld() {
        runAsync("恢复世界") {
            let sess = self.session ?? MobileNewSession()!
            self.session = sess
            if self.isWorldOpen {
                try await self.runOnSimQueue {
                    try? sess.closeWorld()
                }
            }
            let t0 = CFAbsoluteTimeGetCurrent()
            try await self.runOnSimQueue {
                try sess.openWorld(self.configRootPath, dataRoot: self.dataRootPath)
            }
            let ms = (CFAbsoluteTimeGetCurrent() - t0) * 1000.0
            await MainActor.run {
                self.isWorldOpen = true
                self.snapshotStatus = "世界恢复成功 (\(String(format: "%.1f", ms))ms)"
                self.appendLog(self.snapshotStatus)
            }
            try await self.refreshStats(sess: sess)
        }
    }

    func cleanupData() {
        runAsync("清理实验数据") {
            let sess = self.session ?? MobileNewSession()!
            self.session = sess
            try await self.runOnSimQueue {
                try sess.resetData(self.dataRootPath)
            }
            await MainActor.run {
                self.isWorldOpen = false
                self.worldTimeText = "未初始化"
                self.population = 0
                self.eventCount = 0
                self.progress = 0
                self.elapsedMs = 0
                self.realtimeFactor = 0
                self.memoryText = "Heap: - | Sys: - | DB: -"
                self.snapshotStatus = "实验数据已清理"
                self.defaults.removeObject(forKey: self.kLastRealUnix)
                self.defaults.removeObject(forKey: self.kLastWorldSec)
                self.appendLog(self.snapshotStatus)
            }
        }
    }

    // M0.7 T01/T04: Save checkpoint on background & bounded offline catch-up
    func handleDidEnterBackground() {
        guard isWorldOpen, let sess = session else { return }
        var bgTask: UIBackgroundTaskIdentifier = .invalid
        bgTask = UIApplication.shared.beginBackgroundTask(withName: "SaveWorldCheckpoint") {
            UIApplication.shared.endBackgroundTask(bgTask)
            bgTask = .invalid
        }
        simQueue.async { [weak self] in
            try? sess.saveCheckpoint()
            DispatchQueue.main.async {
                self?.defaults.set(Date().timeIntervalSince1970, forKey: self?.kLastRealUnix ?? "")
                self?.appendLog("后台检查点已保存")
                if bgTask != .invalid {
                    UIApplication.shared.endBackgroundTask(bgTask)
                    bgTask = .invalid
                }
            }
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

    func performOfflineCatchupIfNeeded(simulatedOfflineSeconds: Double? = nil) {
        guard isWorldOpen, !isRunning, let sess = session else { return }
        if defaults.bool(forKey: kSimPaused) {
            appendLog("处于暂停状态，跳过离线补算")
            return
        }
        let nowUnix = Int64(Date().timeIntervalSince1970 + (simulatedOfflineSeconds ?? 0))
        let c = currentDeviceConstraints()
        runAsync("离线补算") {
            let resultJSON = try await self.runOnSimQueue {
                var err: NSError?
                let out = sess.runCatchUp(nowUnix, batteryLevel: c.battery, lowPower: c.lowPower, thermalState: c.thermal, memoryPressure: c.memory, error: &err)
                if let err { throw err }
                return out
            }
            await MainActor.run {
                self.appendLog("调度器离线补算完成: \(resultJSON.prefix(160))")
            }
            try await self.refreshStats(sess: sess)
        }
    }

    func cancelActiveSchedulerJob() {
        guard let sess = session, let jobID = activeJobID else { return }
        simQueue.async {
            try? sess.cancelJob(jobID)
        }
    }

    private func runAsync(_ name: String, _ work: @escaping () async throws -> Void) {
        Task {
            do {
                lastError = ""
                try await work()
            } catch {
                lastError = "\(name)失败: \(error.localizedDescription)"
                appendLog(lastError)
            }
        }
    }

    private func runOnSimQueue<T>(_ block: @escaping () throws -> T) async throws -> T {
        try await withCheckedThrowingContinuation { cont in
            simQueue.async {
                do {
                    cont.resume(returning: try block())
                } catch {
                    cont.resume(throwing: error)
                }
            }
        }
    }

    private func refreshStats(sess: MobileSession) async throws {
        let (stateJSON, memJSON) = try await runOnSimQueue { () -> (String, String) in
            var err1: NSError?
            let s = sess.getWorldStateJSON(&err1)
            if let err1 { throw err1 }
            var err2: NSError?
            let m = sess.getMemoryStatsJSON(&err2)
            if let err2 { throw err2 }
            return (s, m)
        }
        let decoder = JSONDecoder()
        let state = try decoder.decode(WorldStateSummary.self, from: Data(stateJSON.utf8))
        let mem = try decoder.decode(MemoryStatsSummary.self, from: Data(memJSON.utf8))
        await MainActor.run {
            self.worldTimeText = "第\(state.day)天 \(state.date) \(state.time) (\(state.world_seconds)s)"
            self.population = state.population
            self.eventCount = state.event_seq
            self.defaults.set(state.world_seconds, forKey: self.kLastWorldSec)
            let heapMB = Double(mem.heap_alloc_bytes) / 1048576.0
            let sysMB = Double(mem.sys_bytes) / 1048576.0
            let dbMB = Double(mem.db_size_bytes) / 1048576.0
            self.memoryText = String(format: "Heap: %.1fMB | Sys: %.1fMB | DB: %.2fMB | G: %d", heapMB, sysMB, dbMB, mem.goroutines)
        }
    }
}

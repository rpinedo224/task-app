import SwiftUI
import WidgetKit

struct SnapshotTask: Decodable, Identifiable {
    let id: String
    let title: String
}

struct WidgetSnapshot: Decodable {
    let today: String?
    let tasks: [SnapshotTask]
}

struct Provider: TimelineProvider {
    func placeholder(in context: Context) -> Entry {
        Entry(date: Date(), tasks: [
            SnapshotTask(id: "1", title: "Answer emails"),
            SnapshotTask(id: "2", title: "Buy oat milk"),
        ])
    }

    func getSnapshot(in context: Context, completion: @escaping (Entry) -> Void) {
        completion(Entry(date: Date(), tasks: loadTasks()))
    }

    func getTimeline(in context: Context, completion: @escaping (Timeline<Entry>) -> Void) {
        let entry = Entry(date: Date(), tasks: loadTasks())
        let next = Calendar.current.date(byAdding: .minute, value: 1, to: Date()) ?? Date().addingTimeInterval(60)
        completion(Timeline(entries: [entry], policy: .after(next)))
    }
}

struct Entry: TimelineEntry {
    let date: Date
    let tasks: [SnapshotTask]
}

struct TaskAppWidgetView: View {
    var entry: Entry

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("Today")
                .font(.system(size: 13, weight: .semibold))
                .foregroundStyle(.secondary)
            if entry.tasks.isEmpty {
                Text("No not-started tasks")
                    .font(.system(size: 13))
                    .foregroundStyle(.secondary)
                Spacer(minLength: 0)
            } else {
                ForEach(visibleTasks) { task in
                    Text(task.title)
                        .font(.system(size: 13, weight: .medium))
                        .lineLimit(1)
                }
                Spacer(minLength: 0)
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
        .padding(14)
        .containerBackground(for: .widget) {
            Color(nsColor: .windowBackgroundColor)
        }
        .widgetURL(URL(string: "taskapp://capture"))
    }

    private var visibleTasks: [SnapshotTask] {
        Array(entry.tasks.prefix(6))
    }
}

struct TaskAppWidget: Widget {
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: "local.task-app.today", provider: Provider()) { entry in
            TaskAppWidgetView(entry: entry)
        }
        .configurationDisplayName("Today")
        .description("Not-started tasks for today.")
        .supportedFamilies([.systemMedium])
    }
}

@main
struct TaskAppWidgetBundle: WidgetBundle {
    var body: some Widget {
        TaskAppWidget()
    }
}

private func loadTasks() -> [SnapshotTask] {
    for url in snapshotURLs() {
        guard let data = try? Data(contentsOf: url), let tasks = decodeTasks(data) else { continue }
        return tasks
    }
    return []
}

private func decodeTasks(_ data: Data) -> [SnapshotTask]? {
    if let snap = try? JSONDecoder().decode(WidgetSnapshot.self, from: data) {
        return snap.tasks
    }
    guard
        let json = try? JSONSerialization.jsonObject(with: data) as? [String: Any],
        let rows = json["tasks"] as? [[String: Any]]
    else {
        return nil
    }
    return rows.compactMap { row in
        guard let id = row["id"] as? String, let title = row["title"] as? String else { return nil }
        return SnapshotTask(id: id, title: title)
    }
}

private func snapshotURLs() -> [URL] {
    var urls: [URL] = []
    for groupID in snapshotGroupIDs() {
        if let group = FileManager.default.containerURL(forSecurityApplicationGroupIdentifier: groupID) {
            urls.append(group.appendingPathComponent("widget-snapshot.json"))
            urls.append(group.appendingPathComponent("Library/Application Support/widget-snapshot.json"))
        }
    }
    let home = FileManager.default.homeDirectoryForCurrentUser
    for groupID in snapshotGroupIDs() {
        urls.append(home.appendingPathComponent("Library/Group Containers/\(groupID)/widget-snapshot.json"))
    }
    return urls
}

private func snapshotGroupIDs() -> [String] {
    var ids = ["group.local.task-app"]
    if let group = Bundle.main.object(forInfoDictionaryKey: "TaskAppGroup") as? String, !group.isEmpty {
        ids.insert(group, at: 0)
    }
    return ids
}

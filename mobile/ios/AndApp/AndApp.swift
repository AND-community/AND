import SwiftUI
import UIKit

@main
struct AndApp: App {
    @StateObject private var kopru = AndKopru()

    var body: some Scene {
        WindowGroup {
            ContentView(kopru: kopru)
                .ignoresSafeArea(.container, edges: .bottom)
                .onOpenURL { url in
                    kopru.baglantiAc(url)
                }
                .onReceive(NotificationCenter.default.publisher(for: UIApplication.willTerminateNotification)) { _ in
                    kopru.kapat()
                }
        }
    }
}

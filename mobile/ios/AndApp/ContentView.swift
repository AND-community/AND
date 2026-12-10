import AndMobile
import Foundation
import Network
import SwiftUI
import UIKit
import UserNotifications
import WebKit

final class AndKopru: NSObject, ObservableObject, MobileBildirimDinleyiciProtocol, MobileDurumDinleyiciProtocol, UNUserNotificationCenterDelegate {
    @Published var acilisAdresi: URL?
    @Published var asama: String = "giris"
    @Published var esSayisi: Int = 0
    @Published var hataMesaji: String?

    private var dugum: MobileDugum?
    private let agIzleyici = NWPathMonitor()
    private let agKuyrugu = DispatchQueue(label: "org.andcommunity.and.netmon")
    private var bildirimlerHazir = false

    override init() {
        super.init()
        bildirimIzniIste()
        dugumBaslat()
        agIzlemeyiBaslat()
    }

    private func bildirimIzniIste() {
        let center = UNUserNotificationCenter.current()
        center.delegate = self
        center.requestAuthorization(options: [.alert, .badge, .sound]) { ok, _ in
            DispatchQueue.main.async {
                self.bildirimlerHazir = ok
            }
        }
    }

    private func veriDizini() -> URL {
        let fm = FileManager.default
        let appSupport = fm.urls(for: .applicationSupportDirectory, in: .userDomainMask).first
            ?? fm.urls(for: .documentDirectory, in: .userDomainMask)[0]
        let dir = appSupport.appendingPathComponent("AND", isDirectory: true)
        try? fm.createDirectory(at: dir, withIntermediateDirectories: true)
        return dir
    }

    private func dugumBaslat() {
        let dir = veriDizini().path
        var hata: NSError?
        guard let d = MobileBaslat(dir, self, self, &hata) else {
            DispatchQueue.main.async {
                self.hataMesaji = hata?.localizedDescription ?? "AND başlatılamadı."
            }
            return
        }
        dugum = d
        let adresMetni = d.acilisAdresi()
        if let url = URL(string: adresMetni) {
            DispatchQueue.main.async {
                self.acilisAdresi = url
            }
        }
    }

    private func agIzlemeyiBaslat() {
        var ilk = true
        agIzleyici.pathUpdateHandler = { [weak self] _ in
            if ilk {
                ilk = false
                return
            }
            self?.dugum?.agDegisti()
        }
        agIzleyici.start(queue: agKuyrugu)
    }

    func baglantiAc(_ url: URL) {
        if url.scheme?.lowercased() == "and" {
            dugum?.girisBaglantisi(url.absoluteString)
            return
        }
        guard url.isFileURL, url.pathExtension.lowercased() == "and" else { return }
        let erisim = url.startAccessingSecurityScopedResource()
        defer {
            if erisim { url.stopAccessingSecurityScopedResource() }
        }
        do {
            let gecici = FileManager.default.temporaryDirectory
                .appendingPathComponent(UUID().uuidString + "-" + url.lastPathComponent)
            try? FileManager.default.removeItem(at: gecici)
            try FileManager.default.copyItem(at: url, to: gecici)
            try dugum?.eklentiPaketiAc(gecici.path)
        } catch {
            DispatchQueue.main.async {
                self.hataMesaji = error.localizedDescription
            }
        }
    }

    func kapat() {
        agIzleyici.cancel()
        dugum?.kapat()
        dugum = nil
    }

    // MARK: - MobileDurumDinleyiciProtocol

    func durumDegisti(_ asama: String?, esSayisi: Int, okunmamisBildirim: Int) {
        DispatchQueue.main.async {
            if let asama { self.asama = asama }
            self.esSayisi = esSayisi
            UIApplication.shared.applicationIconBadgeNumber = max(0, okunmamisBildirim)
        }
    }

    // MARK: - MobileBildirimDinleyiciProtocol

    func bildirimGoster(_ id: String?, kaynak: String?, kaynakEtiket: String?, baslik: String?, metin: String?, tur: String?, hedef: String?, sayac: Int) {
        guard bildirimlerHazir else { return }
        let icerik = UNMutableNotificationContent()
        icerik.title = baslik?.isEmpty == false ? (baslik ?? "AND") : (kaynakEtiket ?? "AND")
        icerik.body = metin ?? ""
        icerik.sound = .default
        icerik.userInfo = [
            "id": id ?? "",
            "kaynak": kaynak ?? "",
            "hedef": hedef ?? "",
        ]
        let kimlik = (id?.isEmpty == false ? id! : UUID().uuidString)
        let istek = UNNotificationRequest(identifier: kimlik, content: icerik, trigger: nil)
        UNUserNotificationCenter.current().add(istek)
    }

    func userNotificationCenter(_ center: UNUserNotificationCenter, willPresent notification: UNNotification, withCompletionHandler completionHandler: @escaping (UNNotificationPresentationOptions) -> Void) {
        completionHandler([.banner, .sound, .badge])
    }
}

struct ContentView: View {
    @ObservedObject var kopru: AndKopru

    var body: some View {
        ZStack {
            Color(red: 8.0 / 255.0, green: 8.0 / 255.0, blue: 11.0 / 255.0)
                .ignoresSafeArea()
            if let url = kopru.acilisAdresi {
                AndWebView(url: url)
            } else if let hata = kopru.hataMesaji {
                VStack(spacing: 12) {
                    Text("AND başlatılamadı")
                        .font(.headline)
                        .foregroundColor(.white)
                    Text(hata)
                        .font(.subheadline)
                        .foregroundColor(.secondary)
                        .multilineTextAlignment(.center)
                }
                .padding()
            } else {
                ProgressView("AND başlatılıyor…")
                    .foregroundColor(.white)
            }
        }
    }
}

private struct AndWebView: UIViewRepresentable {
    let url: URL

    func makeUIView(context: Context) -> WKWebView {
        let cfg = WKWebViewConfiguration()
        cfg.allowsInlineMediaPlayback = true
        let wv = WKWebView(frame: .zero, configuration: cfg)
        wv.isOpaque = false
        wv.backgroundColor = UIColor(red: 8.0 / 255.0, green: 8.0 / 255.0, blue: 11.0 / 255.0, alpha: 1.0)
        wv.scrollView.contentInsetAdjustmentBehavior = .automatic
        wv.navigationDelegate = context.coordinator
        wv.load(URLRequest(url: url))
        return wv
    }

    func updateUIView(_ uiView: WKWebView, context: Context) {
        if uiView.url == nil {
            uiView.load(URLRequest(url: url))
        }
    }

    func makeCoordinator() -> Coordinator {
        Coordinator()
    }

    final class Coordinator: NSObject, WKNavigationDelegate {
        func webView(_ webView: WKWebView, decidePolicyFor navigationAction: WKNavigationAction, decisionHandler: @escaping (WKNavigationActionPolicy) -> Void) {
            guard let target = navigationAction.request.url else {
                decisionHandler(.allow)
                return
            }
            if target.host == "127.0.0.1" || target.host == "localhost" {
                decisionHandler(.allow)
                return
            }
            if navigationAction.navigationType == .linkActivated {
                UIApplication.shared.open(target)
                decisionHandler(.cancel)
                return
            }
            decisionHandler(.allow)
        }
    }
}

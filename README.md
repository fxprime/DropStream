# DropStream

**All local. Drop videos into your browser, scan one QR code, and watch in VLC.**

[Download v0.1.0](https://github.com/fxprime/DropStream/releases/tag/v0.1.0) · [ภาษาไทย](#ภาษาไทย) · [MIT license](LICENSE)

![DropStream demo with example videos and a non-live QR code](docs/demo.gif)

DropStream turns a selection of videos on your computer into a temporary M3U playlist on your home network. The browser reads the requested parts of each file as you watch. There is no whole-file import, cloud account, analytics, CDN or remote QR service. After downloading the sender, you can disconnect your network from the internet.

## Watch on your phone

1. Unzip the [release](https://github.com/fxprime/DropStream/releases/latest) for your computer. Launch DropStream and leave its browser tab open. On Linux, run `./DropStream` from a terminal. The macOS launcher contains both Intel and Apple silicon builds. Windows and Linux builds target x64.
2. Put both devices on the same trusted LAN. Pick the computer's private IPv4 address for Wi-Fi or Ethernet. If needed, allow incoming local connections for DropStream.
3. Optionally enable **Require a PIN** before adding files. The username is `drop`. Use the six digits shown in the controller as the password.
4. Drag videos into the page or choose **Add videos**. Scan **Open VLC** on your phone. If the camera treats it as text, switch to **HTTP**, copy the decoded address, and paste it into VLC's network stream field.
5. Add, remove or reorder clips. The URL stays the same while the playlist is nonempty. If VLC has already loaded the queue, reopen the original M3U URL from its history to refresh it. The server does not push queue changes to VLC.

**Stop sharing**, removing the last video, closing the tab or reloading the page ends the session. The idle launcher exits after about 90 seconds. Keep the computer awake and the tab active. A browser that suspends background tabs can interrupt playback.

## What stays local

- The controller binds to IPv4 loopback. A local WebSocket requests slices up to 1 MiB from files selected in the tab. The server does not accept local filesystem paths.
- The playback server binds to the selected private IPv4 address and serves an unguessable session URL. Anyone who can access it can see filenames and play or save all current and future clips in that session.
- The optional PIN uses HTTP Basic authentication for the playlist and media. **HTTP is unencrypted.** Use a trusted LAN only. Do not forward the port. A player may prompt separately for individual files. History and cached media can remain on the receiving device.
- No transcoding. Playback depends on the receiving player and network speed. QR handling varies by scanner and mobile OS. Guest Wi-Fi isolation may block the connection.

## Build and test

Go 1.23+ is required to build. Dependencies download at build time. The executable includes the web UI, QR generator and HTTP server.

```sh
cd Server
go test ./...
go build -trimpath -o ../DropStream .
cd ..
./DropStream
```

On Windows build with `go build -trimpath -o ../DropStream.exe .` in Server. To print the local URL without opening a browser, set `DROPSTREAM_NO_OPEN=1`. To package all releases on macOS with Xcode command line tools, run `./build.sh release`.

This is an early release. macOS builds are ad-hoc signed and not notarized. Windows builds are unsigned. Your OS may block them. Building from source is an alternative. Development checks cover Chrome and VLC on macOS. Physical Android and iOS playback, Intel Macs, Windows and Linux still need device testing.

## ภาษาไทย

**วิดีโออยู่ในเครื่อง ส่งผ่านเครือข่ายที่บ้านได้โดยไม่ต้องใช้อินเทอร์เน็ตหลังดาวน์โหลด**

1. แตกไฟล์และเปิด DropStream บนคอมพิวเตอร์ หน้าจัดเพลย์ลิสต์จะเปิดในเบราว์เซอร์ กด **ไทย** เพื่อเปลี่ยนภาษา
2. เลือก IP ของ Wi-Fi หรือ Ethernet ที่อยู่ในเครือข่ายเดียวกับมือถือ หากต้องการใช้ PIN ให้เปิดก่อนเพิ่มวิดีโอ ชื่อผู้ใช้คือ `drop` รหัสผ่านเป็นเลขหกหลักที่แสดงบนหน้าจอ
3. ลากไฟล์เข้าหน้าเว็บ สแกน QR ด้วยมือถือ หากกล้องเปิด VLC ไม่ได้ ให้เลือก **HTTP** แล้วคัดลอกลิงก์จาก QR ไปวางในเมนูสตรีมของ VLC
4. เปิดแท็บไว้และอย่าให้เครื่องพัก เพิ่มหรือเรียงคลิปได้โดยไม่ต้องสแกนใหม่ หากคิวใน VLC ยังเหมือนเดิมให้เปิดลิงก์เดิมจากประวัติอีกครั้ง

ใช้เฉพาะเครือข่ายที่ไว้ใจได้ เพราะ HTTP ไม่มีการเข้ารหัส ผู้ที่มีสิทธิ์เข้าถึงลิงก์สามารถบันทึกไฟล์และดูคลิปที่เพิ่มใหม่ได้ กดหยุดแชร์ ลบคลิปสุดท้าย ปิดหรือรีโหลดแท็บเพื่อยกเลิกลิงก์

## License

MIT. See [third-party notices](THIRD_PARTY_NOTICES.txt). DropStream is independent of VideoLAN.

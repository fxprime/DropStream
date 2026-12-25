# DropStream

**All local. Drop photos and videos into your browser, scan one QR code, and watch in your phone browser or VLC.**

[Download latest release](https://github.com/fxprime/DropStream/releases/latest) · [ภาษาไทย](#ภาษาไทย) · [MIT license](LICENSE)

![DropStream demo with example videos and a non-live QR code](docs/demo.gif)

DropStream turns photos and videos on your computer into a live browser playlist and an M3U stream on your home network. The browser reads the requested parts of each file as you watch. There is no whole-file import, cloud account, analytics, CDN or remote QR service. After downloading the sender, you can disconnect your network from the internet.

## Watch on your phone

1. Unzip the [release](https://github.com/fxprime/DropStream/releases/latest) for your computer. Launch DropStream and leave its browser tab open. On Linux, run `./DropStream` from a terminal. The macOS launcher contains both Intel and Apple silicon builds. Windows and Linux builds target x64.
2. Put both devices on the same trusted LAN. Pick the computer's private IPv4 address for Wi-Fi or Ethernet. If needed, allow incoming local connections for DropStream.
3. Optionally enable **Require a PIN** before adding files. The username is `drop`. Use the six digits shown in the controller as the password.
4. Drag photos or videos into the page or choose **Add files**. With **Browser** selected, scan the QR and tap Play on your phone. You can seek, go full screen, skip tracks or select a title. The player tries to advance when each video ends. Your browser may require another tap.
5. Add, remove or reorder clips. The browser player updates automatically. Reordering keeps your current video and playback position. Removing the current clip selects its replacement or the last remaining clip. The URL stays the same until sharing ends.
6. For files your browser cannot play, switch to **VLC** or paste the **M3U** URL into a network player. VLC may need you to reopen the original URL to refresh its queue.

The browser player uses server-sent events and fetches a fresh snapshot when you return to the tab. Browsers without EventSource poll every 2.5 seconds. The player receives updates from the sender and cannot edit the shared queue.

**Stop sharing**, removing the last item, closing the tab or reloading the page ends the session. The idle launcher exits after about 90 seconds. Keep the computer awake and the tab active. A browser that suspends background tabs can interrupt playback.

## Photos and file order

DropStream preserves the order supplied by the browser for each drop or file selection. New batches go to the end. Your file manager may change the order before handing files to the browser. Use the arrows to adjust the result.

In **Browser** mode, mix JPG/JPEG, PNG, WebP, GIF and AVIF images with videos. The first photo stays on screen until you navigate or tap **Slideshow**. Choose 2, 5, 10 or 30 seconds per photo. Tap the photo to expand it. Image support depends on the receiving browser. External players control their own image timing.

Original files may contain camera metadata, including GPS coordinates. Remove sensitive metadata before sharing.

## Touch controls in the browser player

- Swipe left for the next item or right for the previous one. On videos, swipe above the playback controls.
- Pinch with two fingers to zoom a photo or inline video up to 5×. Pinching pauses a running photo slideshow.
- Drag with one finger to pan while zoomed. Double-tap to reset to 1× before swiping between items.
- The Previous and Next buttons remain available. Switching items resets zoom.

These gestures apply to **Browser** mode. VLC and native full-screen players use their own controls.

## VLC Smart Queue (experimental)

Select **VLC Smart Queue** before scanning. Turn off repeat and shuffle in VLC. If the camera does not launch VLC, check **Show plain M3U link in QR**, then copy the decoded URL into VLC’s network stream field.

Add videos **before the current batch finishes**. A final nested playlist asks DropStream for newly added videos. Each new batch gets its own continuation. With no new clips, playback ends. Reopen the same Smart Queue URL to start again. Different viewers can follow the same link independently.

This does not rearrange the queue already loaded by VLC. Removing a shared clip invalidates its link. Use **Browser** to see edits immediately. Tested with VLC on macOS across two additions. Mobile players may skip or preload nested playlists.

## Languages

Use the globe menu on the sender or player to switch languages independently without interrupting playback. DropStream follows browser preferences initially and saves your choice in local storage for the current origin. A fresh session usually gets a new port, so it may start in the browser language again. Native video controls follow your browser's own language settings.

English · ไทย · Русский · Українська · 简体中文 · 繁體中文 · 日本語 · 한국어 · Español · Português (Brasil) · Français · Deutsch · العربية · हिन्दी · Bahasa Indonesia · Tiếng Việt

All translations ship with the app and work offline. Translation corrections are welcome.

## What stays local

- The controller binds to IPv4 loopback. A local WebSocket requests slices up to 1 MiB from files selected in the tab. The server does not accept local filesystem paths.
- The playback server binds to the selected private IPv4 address and serves an unguessable session URL. Anyone who can access it can see filenames and play or save all current and future clips in that session.
- The optional PIN uses HTTP Basic authentication for the playlist and media. **HTTP is unencrypted.** Use a trusted LAN only. Do not forward the port. A player may prompt separately for individual files. History and cached media can remain on the receiving device.
- Browser mode tries the original file first. When the player reports a decoding or format error, or loads audio without video dimensions, it retries once with local FFmpeg conversion. VLC and M3U keep the original URLs. Playback depends on the receiving player and network speed. QR handling varies by scanner and mobile OS. Guest Wi-Fi isolation may block the connection.

## Optional browser conversion

Install FFmpeg on the sender with H.264 and AAC encoding support. DropStream looks on PATH, in /opt/homebrew/bin and in standard Unix bin directories. No FFmpeg binary is bundled. On macOS the sender tries VideoToolbox first and falls back to libx264 on startup failure.

The converted response is streamed as fragmented MP4 up to 1080p at 30 fps, with stereo AAC when audio is present. No converted file is saved. Two simultaneous conversion processes per sender are allowed. When DropStream can read the original duration from MP4 metadata or ffprobe alongside FFmpeg, the slider spans the entire track. Release it to restart local conversion near the selected time. FFmpeg builds supporting -readrate_initial_burst aim for about 12 seconds of lead during normal playback. Files without a readable duration use the browser’s native controls. Alternative audio tracks and subtitles are not included in this response. If playback starts without a first frame for six seconds, the player checks that the sender can return a byte range and retries with H.264. Slow startup can also trigger conversion. Pause and resume a converted video to retry the original at the current position. Use VLC for full access to the original.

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

This is an early release. macOS builds are ad-hoc signed and not notarized. Windows builds are unsigned. Your OS may block them. Building from source is an alternative. Development checks cover Chrome (including a mobile viewport) and VLC on macOS. Physical Android and iOS playback, Intel Macs, Windows and Linux still need device testing.

## ภาษาไทย

**วิดีโออยู่ในเครื่อง ส่งผ่านเครือข่ายที่บ้านได้โดยไม่ต้องใช้อินเทอร์เน็ตหลังดาวน์โหลด**

1. แตกไฟล์และเปิด DropStream บนคอมพิวเตอร์ หน้าจัดเพลย์ลิสต์จะเปิดในเบราว์เซอร์ เลือก **ไทย** จากเมนู 🌐 เพื่อเปลี่ยนภาษา
2. เลือก IP ของ Wi-Fi หรือ Ethernet ที่อยู่ในเครือข่ายเดียวกับมือถือ หากต้องการใช้ PIN ให้เปิดก่อนเพิ่มวิดีโอ ชื่อผู้ใช้คือ `drop` รหัสผ่านเป็นเลขหกหลักที่แสดงบนหน้าจอ
3. ลากรูปภาพหรือวิดีโอเข้าหน้าเว็บ เลือก **เว็บ** แล้วสแกน QR ด้วยมือถือ แตะเล่นเพื่อเริ่มดู เลือกคลิป เลื่อนเวลา หรือดูเต็มจอได้โดยไม่ต้องติดตั้ง VLC
4. เปิดแท็บผู้ส่งไว้และอย่าให้เครื่องพัก เมื่อเพิ่ม ลบ หรือเรียงคลิป คิวบนเว็บมือถือจะอัปเดตเอง หากคลิปที่กำลังดูยังอยู่ในรายการ วิดีโอจะเล่นต่อจากตำแหน่งเดิม
5. เว็บจะลองเล่นต้นฉบับก่อน หากถอดรหัสไม่ได้จะลองแปลงเป็น H.264/AAC ผ่าน FFmpeg บนเครื่องส่ง ถ้าอ่านความยาวจากไฟล์ MP4 หรือ ffprobe ได้ แถบเวลาจะแสดงเต็มคลิป เมื่อปล่อยแถบเลื่อน ระบบจะเริ่มแปลงใหม่ใกล้จุดที่เลือก หากต้องการต้นฉบับ ให้เลือก **VLC** หรือคัดลอกลิงก์ **M3U** ไปเปิดในแอปเล่นวิดีโอ ใน VLC อาจต้องเปิดลิงก์เดิมอีกครั้งเพื่อโหลดคิวล่าสุด

6. หากใช้ **VLC Smart Queue** ให้ปิดการเล่นซ้ำและการสุ่มใน VLC แล้วเพิ่มคลิปก่อนคิวจบ เมื่อจบแต่ละชุด VLC จะตรวจหาคลิปที่เพิ่มใหม่ ถ้าไม่มีจะหยุดเล่น หากกล้องไม่เปิด VLC ให้เลือก QR แบบลิงก์ M3U ธรรมดาในโหมดนี้แล้วนำลิงก์ไปเปิดใน VLC โหมดนี้ยังอยู่ระหว่างทดลองบนมือถือ

**ท่าทางในโหมดเว็บ** ปัดซ้ายเพื่อดูรายการถัดไป ปัดขวาเพื่อย้อนกลับ บนวิดีโอให้ปัดเหนือแถบควบคุม ใช้สองนิ้วซูมได้สูงสุด 5 เท่า ขณะซูมให้ลากนิ้วเดียวเพื่อเลื่อนภาพ แล้วแตะสองครั้งเพื่อคืนขนาด 1× ก่อนปัดเปลี่ยนรายการ การซูมจะหยุดสไลด์โชว์ชั่วคราว

**รูปภาพและลำดับไฟล์** แอปเรียงตามลำดับที่เบราว์เซอร์ได้รับ และต่อไฟล์ชุดใหม่ไว้ท้ายรายการ หากตัวเลือกไฟล์ส่งลำดับต่างจากที่ต้องการ ให้ใช้ปุ่มลูกศรปรับได้ ในโหมดเว็บ แตะรูปเพื่อขยาย หรือเลือก **สไลด์โชว์** เพื่อเปลี่ยนรูปทุก 2, 5, 10 หรือ 30 วินาที รูปต้นฉบับอาจมีพิกัด GPS ติดมาด้วย

ใช้เฉพาะเครือข่ายที่ไว้ใจได้ เพราะ HTTP ไม่มีการเข้ารหัส ผู้ที่มีสิทธิ์เข้าถึงลิงก์สามารถบันทึกไฟล์และดูคลิปที่เพิ่มใหม่ได้ กดหยุดแชร์ ลบคลิปสุดท้าย ปิดหรือรีโหลดแท็บเพื่อยกเลิกลิงก์

## License

MIT. See [third-party notices](THIRD_PARTY_NOTICES.txt). DropStream is independent of VideoLAN.

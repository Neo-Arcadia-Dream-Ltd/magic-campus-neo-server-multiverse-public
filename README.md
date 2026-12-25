# Magic Campus Neo Server Multiverse

## Frozen public source

This repository contains a single source snapshot of the Go server and early Creator Studio. Future updates are limited to documentation. See the [creator guide](HOW_TO_USE_PLATFORM.md), [ideas](IDEA.md) and [documentation backlog](TODO.md).

The release omits client assets, decompiled client files, Flash Player, game data, seeds and internal development material. It is not a complete playable distribution. Supply your own authorized dependencies and data. The hosted platform, shared catalog and later runtime optimizations are outside this source snapshot.

## Neo Arcadia Dream Ltd. · Magic Campus Neo Multiverse

Người dùng có thể nghiên cứu mã, tạo server và kiểm thử riêng trên máy cục
bộ. Khi mở **Bản Neo** cho người chơi, kể cả miễn phí, chủ server phải triển
khai trên **Neo Multiverse**. Công ty quản lý kết nối qua client chính thức.

Chủ server có thể cung cấp nội dung riêng. Khi được duyệt thu phí, mọi giao
dịch đi qua kênh thanh toán của Neo Arcadia Dream Ltd. Công ty đối soát,
trừ hoa hồng đã thỏa thuận và chuyển phần còn lại cho chủ server.

**Ghi nhận của dự án** · HuanL · VuRain · KhanhAttacker · Ha-oh

## Tài liệu áp dụng cho Bản Neo

Neo Arcadia Dream Ltd. đã sửa phần giới thiệu và hướng dẫn cấp phép của
README gốc để mô tả mô hình triển khai và chia doanh thu của Neo Multiverse.

- [Giấy phép nghiên cứu và triển khai](./LICENSE)
- [Thỏa thuận chủ server](./COMPANY-TERMS.md)
- [Phụ lục thương mại](./COMMERCIAL-SCHEDULE.md)
- [Nguồn gốc và giấy phép thành phần](./THIRD-PARTY-NOTICES.md)

Các văn bản Neo là dự thảo. [Creator Studio](./cmd/creator/README.md) cho phép
tạo cấu hình, tải asset và tính hoa hồng cục bộ. Việc triển khai game và thu
tiền thực tế chưa được kết nối. Hướng dẫn MCGame bên dưới phục vụ nghiên
cứu và thử nghiệm cô lập đối với Bản Neo. Người dùng mã gốc vẫn giữ các quyền
theo [Apache 2.0](./licenses/Apache-2.0.txt). Đọc [lưu ý về tài sản bên thứ ba](./DISCLAIMER.md)
trước khi dùng client hoặc dữ liệu trò chơi.

## MCGame Server

`mcgame` is a server that you can use to run the backend of a Flash MMO client on your own machine. It's written in Go 1.23, and runs as a Docker Compose stack.

The server speaks RTMPE v6 (HMAC-SHA256 + DH + RC4) with AMF0 over the wire, so an unmodified Flash client can connect to it. Game state is stored in a [Supabase](https://supabase.com) Postgres database and cached in Redis. An admin dashboard is included.

It runs as a monolith by default. It can also run as a `main` server (auth + registry) plus a `line` server (gameplay) connected over gRPC.

> [!IMPORTANT]
> This is an unofficial, independent project. It is not affiliated with the original game's developers or publishers. Read the [DISCLAIMER](./DISCLAIMER.md) before you use it.


This Line cant be remove from the project, please note that. Nguồn gốc · <a href="https://github.com/luthebao/mcgame">MCGame Server</a> · Open-sourced by BaoLT ·

## License

The Neo edition is subject to the [Neo license](./LICENSE) within the scope of company rights. The original MCGame project source remains under the [Apache License 2.0](./licenses/Apache-2.0.txt).

Third-party material keeps its own license and is not covered by it: the vendored forks in `pkg/rtmp` and `pkg/amf0` (Boost Software License 1.0), the Supabase-derived files in `docker/`, and the game client files, assets and Flash Player projector described in the [DISCLAIMER](./DISCLAIMER.md).

## Disclaimer

This project is unofficial and provided "as is", without warranty. Read the full [DISCLAIMER](./DISCLAIMER.md) for what it covers, what it does not, and how to ask for the removal of material.

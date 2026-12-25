# Nguồn gốc và phạm vi quyền

## Magic Campus Neo Server Multiverse

[Giấy phép Neo](./LICENSE) áp dụng cho bản kết hợp trong phạm vi quyền của
Neo Arcadia Dream Ltd. So với [MCGame tại da07d97](https://github.com/luthebao/mcgame/tree/da07d97114ce95bab975d80ece7413483fb541f1),
phần bổ sung được xác định hiện gồm nội dung giới thiệu và điều khoản mới,
phần nhận diện trong `dashboard/src/app/layout.tsx`, `dashboard/src/app/login/page.tsx`,
`dashboard/src/components/sidebar.tsx` và thông báo khởi động tại
`cmd/gameserver/main.go`, trong phạm vi được bảo hộ và thuộc quyền Công ty.
Creator Studio tại `cmd/creator/` và mô-đun `native/neo-upload.cpp` là công cụ bổ sung của bản Neo, theo
[giấy phép Neo](./LICENSE) trong phạm vi quyền của công ty.
Các tệp hỗn hợp vẫn chứa mã gốc. Cập nhật danh mục khi thêm thành phần mới.

## MCGame Server

**Open-sourced by BaoLT** · [luthebao/mcgame](https://github.com/luthebao/mcgame)
· [Apache License 2.0](./licenses/Apache-2.0.txt).
Giữ các thông báo liên quan và đánh dấu rõ tệp sửa đổi. Bản tham chiếu
không có tệp NOTICE riêng ở thư mục gốc.

## Thành phần khác

- `pkg/rtmp` và `pkg/amf0` là các bản sửa đổi từ [go-rtmp](https://github.com/yutopp/go-rtmp)
  và [go-amf0](https://github.com/yutopp/go-amf0). Giữ thông báo tác giả và
  [Boost Software License 1.0](./licenses/Boost-1.0.txt).
- Tệp kế thừa từ Supabase trong `docker/` theo điều kiện của nguồn tương ứng.
- Xem [DISCLAIMER.md](./DISCLAIMER.md) về mã client dịch ngược, Flash Player,
  tài sản game và dữ liệu seed. Không mặc nhiên coi các tệp này là client
  chính thức của Neo hoặc tài sản có quyền thương mại.

Trước khi phát hành mã, bản nhị phân hoặc ảnh container, rà soát phụ thuộc và
quyền với từng tài sản, loại thành phần chưa được phép phân phối và đóng gói
các giấy phép cùng thông báo cần thiết. Danh mục này chưa kiểm kê toàn bộ
phụ thuộc chuyển tiếp.

# Copy awaiting the screen spec

`copy-to-arb.py` reads these strings after the tables in `docs/design/ui/`. The
`proposals` words come from the review block in
`docs/design/proposal-sources.md`. The others state rules of
`docs/design/mobile-sync.md` and `docs/design/mobile-auth.md` that the tables do
not name yet. Delete a row here when the screen spec gains its key; a key in
both places is an error.

| Key                             | Vietnamese                    | English                           |
| ------------------------------- | ----------------------------- | --------------------------------- |
| `proposalsNewContent`           | Nội dung mới                  | New content                       |
| `proposalsMoreClaims(n)`        | Xem thêm {n} mục              | Show {n} more                     |
| `proposalsSourceOwner`          | Bạn nói trong cuộc trò chuyện | You said it in the chat           |
| `proposalsSourceDocument(note)` | Tài liệu bạn đưa, “{note}”    | A document you gave, “{note}”     |
| `proposalsSourceResume(note)`   | CV khác của bạn, “{note}”     | Another resume of yours, “{note}” |
| `proposalsSourceProject(note)`  | Dự án “{note}” trong thư viện | Library project “{note}”          |
| `signOutUnsentProjects(n)` | {n} dự án còn thay đổi chưa gửi. Nếu đăng xuất, các thay đổi đó sẽ mất. | {n, plural, =1{1 project has} other{{n} projects have}} unsent changes. If you sign out, they are lost. |
| `sessionOtherProjects(n)` | Thiết bị này còn thay đổi chưa gửi của tài khoản trước trong {n} dự án. Nếu tiếp tục, chúng sẽ bị xóa. | This device holds unsent changes from the earlier account in {n, plural, =1{1 project} other{{n} projects}}. If you continue, they are deleted. |
| `signOutKeptOnDevice` | Thiết bị này chưa xóa được thông tin đăng nhập đã lưu. Ứng dụng sẽ không dùng lại và sẽ thử xóa khi mở lần sau. | This device couldn't delete the stored sign-in. The app won't use it again and tries to delete it the next time it opens. |
| `projectJournalUnreadable` | Không đọc được các thay đổi chưa gửi trên thiết bị này. Dự án đã được tải lại từ máy chủ. | The unsent changes on this device couldn't be read. The project was loaded again from the server. |
| `unreadableKept` | Bạn có thể sao chép phần còn lại dưới dạng văn bản. Khi đóng thông báo này, phần đó sẽ bị xóa. | You can copy what is left as text. Closing this notice deletes it. |

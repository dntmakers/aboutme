import { a, b, c, type KnowledgeArticle, t } from '../types';

const article: KnowledgeArticle = {
  lead: [
    t('Ai cũng viết được “làm website bán hàng bằng React”. Một dự án thuyết '
      + 'phục hơn khi người đọc mở được liên kết, xem được code, và biết chính '
      + 'xác bạn làm phần nào. Bài này chỉ cách viết một dự án kiểm tra được, '
      + 'và cách dùng thư viện dự án trên aboutme.vn để viết nó một lần cho '
      + 'nhiều CV.'),
  ],
  sections: [
    {
      id: 'checkable',
      heading: 'Một dự án người đọc kiểm tra được',
      blocks: [
        {
          kind: 'paragraph',
          runs: [t('Một dự án trong CV cần trả lời năm câu hỏi:')],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [b('Nó làm gì:'), t(' một câu, nói rõ hệ thống gì và ai dùng.')],
            [
              b('Vai trò của bạn:'),
              t(' bạn làm phần nào, trong nhóm mấy người.'),
            ],
            [
              b('Công nghệ:'),
              t(' tên chính xác, như '),
              c('Spring Boot'),
              t(', '),
              c('PostgreSQL'),
              t('.'),
            ],
            [
              b('Kết quả:'),
              t(' thứ đã chạy được, kèm con số nếu con số có thật.'),
            ],
            [
              b('Liên kết:'),
              t(' repository hoặc bản demo, để người đọc tự mở ra xem.'),
            ],
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text:
            'Ứng dụng mượn sách cho thư viện khoa\nBackend Developer, nhóm '
            + '4 người · 02/2026 – 06/2026\nXây dựng REST API mượn và trả '
            + 'sách bằng Spring Boot và PostgreSQL; thay cho sổ giấy, 320 '
            + 'sinh viên dùng trong học kỳ đầu.\n'
            + 'https://example.com/library-app',
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text:
            'Website bán hàng\nLàm website bán hàng bằng React, Node.js, '
            + 'MongoDB.',
          note: [
            t('Không biết bạn làm phần nào, kết quả ra sao, và không có '
              + 'liên kết nào để mở.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Đồ án tốt nghiệp ngắn, chưa có liên kết, có thể chỉ là một gạch '
              + 'đầu dòng trong mục Học vấn. Khi đã có liên kết repository, '
              + 'hãy đưa nó sang mục Dự án cùng phạm vi và kết quả, đừng ghi '
              + 'lặp ở cả hai nơi. Cách viết phần kết quả có trong bài '),
            a(
              'Viết gạch đầu dòng có kết quả, không chỉ có nhiệm vụ',
              '/guide/achievement-bullets',
            ),
            t('.'),
          ],
        },
      ],
    },
    {
      id: 'write-once',
      heading: 'Viết một lần, dùng cho nhiều CV',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Trên aboutme.vn, dự án không nằm riêng trong từng CV. Bạn '
              + 'viết nó một lần ở trang '),
            a('Dự án', '/app/projects'),
            t(': tên, vai trò, công nghệ, kết quả, liên kết, thời gian và mô '
              + 'tả. Sau đó bạn chọn CV nào hiển thị nó.'),
          ],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [
              t('Không có gì tự hiện ra. Dự án chỉ xuất hiện trên những CV '
                + 'bạn đã thêm nó vào.'),
            ],
            [
              t('Mỗi CV được chọn nhận một mục dự án gọn, điền sẵn từ thư '
                + 'viện. Bạn rút gọn hoặc viết lại mục đó cho hợp với nơi '
                + 'ứng tuyển; phần chữ trong CV nào là của riêng CV đó.'),
            ],
            [
              t('Một dự án có thể có nội dung bằng nhiều ngôn ngữ. Trang '
                + 'dự án dùng bản cùng ngôn ngữ với CV; chưa có bản đó thì '
                + 'dùng ngôn ngữ mặc định của dự án.'),
            ],
            [
              t('Thư viện dự án là riêng tư. Dự án không có địa chỉ công '
                + 'khai nào cho tới khi nó nằm trên một CV đã xuất bản.'),
            ],
          ],
        },
      ],
    },
    {
      id: 'project-page',
      heading: 'Mỗi dự án có một trang riêng',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Khi CV đã xuất bản, mỗi dự án đang hiển thị trên CV đó có một '
              + 'trang riêng, nằm dưới địa chỉ của CV. Trên trang CV, tên dự '
              + 'án trở thành liên kết tới trang này, và thanh đầu trang có '
              + 'thêm liên kết “Dự án” dẫn tới danh sách.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Trang dự án hiển thị tên, vai trò, thời gian, công nghệ, kết '
              + 'quả, mô tả, liên kết repository và demo, cùng liên kết quay '
              + 'về CV. Nó không thêm thông tin liên hệ nào ngoài những gì '
              + 'trang CV đã có.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [t('Trang dự án đi theo cài đặt xuất bản của CV:')],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [t('Hủy xuất bản CV thì trang dự án cũng không còn.')],
            [
              t('Bật “Yêu cầu đăng nhập để xem” cho CV thì trang dự án '
                + 'cũng nằm sau bước đăng nhập đó.'),
            ],
            [
              t('Ẩn hoặc gỡ mục dự án khỏi CV thì trang của nó dưới CV đó '
                + 'không còn.'),
            ],
            [
              t('Công cụ tìm kiếm chỉ được lập chỉ mục trang dự án khi CV '
                + 'bật “Hiện trên công cụ tìm kiếm và AI”.'),
            ],
          ],
        },
        {
          kind: 'note',
          runs: [
            t('Sửa một dự án đang hiển thị trên CV công khai thì thay đổi '
              + 'hiện ngay trên trang dự án. Nếu cùng một dự án nằm trên hai '
              + 'CV công khai, người đọc cả hai có thể nhận ra chúng thuộc '
              + 'về cùng một người.'),
          ],
        },
      ],
    },
    {
      id: 'github-evidence',
      heading: 'Bằng chứng từ GitHub',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Trong một dự án ở thư viện, bạn chọn “Thêm bằng chứng từ '
              + 'GitHub” rồi kết nối tài khoản GitHub của mình. Kết nối này '
              + 'không xin GitHub quyền nào ngoài thông tin công khai. Bạn tự '
              + 'chọn từng mục muốn gắn: một kho mã (repository) công khai của '
              + 'bạn, một pull request của bạn đã được merge, một bản phát '
              + 'hành (release) của bạn, hoặc một đường dẫn GitHub bạn dán '
              + 'vào.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('aboutme.vn kiểm tra từng mục bạn chọn với tài khoản GitHub '
              + 'đã kết nối. Mục nào đạt điều kiện thì trang dự án hiện nó '
              + 'kèm một nhãn và ngày kiểm tra.'),
          ],
        },
        {
          kind: 'table',
          caption: '“Đã xác nhận” nghĩa là gì',
          head: ['Loại', 'Được xác nhận khi', 'Nhãn trên trang dự án'],
          rows: [
            [
              'Kho mã (repository)',
              'Công khai, không phải fork, và chủ sở hữu là tài khoản bạn '
              + 'đã kết nối',
              'Chủ sở hữu kho mã này',
            ],
            [
              'Pull request',
              'Đã được merge, nằm trong repository công khai, và tác giả là '
              + 'bạn',
              'Tác giả của pull request đã được merge',
            ],
            [
              'Bản phát hành (release)',
              'Đã phát hành chứ không phải bản nháp, nằm trong repository '
              + 'công khai, và tác giả là bạn',
              'Tác giả của bản phát hành này',
            ],
          ],
        },
        {
          kind: 'paragraph',
          runs: [t('Những thứ không bao giờ được tính:')],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [t('Repository riêng tư.')],
            [
              t('Repository thuộc một tổ chức, kể cả khi bạn là thành '
                + 'viên. Với dự án nhóm nằm trong repository như vậy, hãy '
                + 'gắn các pull request của bạn đã được merge.'),
            ],
            [
              t('Commit, danh sách contributor, issue, số sao và biểu đồ '
                + 'đóng góp.'),
            ],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Không có điểm số hay xếp hạng nào. Nhãn chỉ nói đúng điều '
              + 'GitHub ghi nhận, ví dụ bạn là tác giả của pull request đó; nó '
              + 'không khẳng định bạn làm cả dự án một mình. aboutme.vn không '
              + 'tự kiểm tra lại ở phía sau: mỗi mục giữ ngày kiểm tra của nó '
              + 'cho tới khi bạn bấm “Kiểm tra lại”. Mục nào không còn đạt '
              + 'điều kiện sẽ mất nhãn và chỉ còn là một liên kết thường.'),
          ],
        },
        {
          kind: 'note',
          runs: [
            t('Mỗi dự án gắn được tối đa 10 mục. Trang dự án sẽ dẫn tới '
              + 'hoạt động GitHub của bạn, và mọi CV hiển thị dự án đó đều '
              + 'hiện các mục này.'),
          ],
        },
      ],
    },
    {
      id: 'choose',
      heading: 'Chọn hai, ba dự án',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Đừng đưa mọi thứ từng làm vào một CV. Hai hoặc ba dự án sát '
              + 'với vị trí ứng tuyển thường có ích hơn một danh sách dài. '
              + 'Vì dự án nằm trong thư viện, mỗi CV có thể chọn một bộ khác '
              + 'nhau.'),
          ],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [t('Ưu tiên dự án dùng đúng stack mà tin tuyển dụng nêu.')],
            [t('Ưu tiên dự án có kết quả và có liên kết hơn dự án chỉ có '
              + 'tên.')],
            [t('Dự án không phải giải thưởng. Giải thưởng nằm ở mục Học vấn.')],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Liên kết GitHub ở phần liên hệ cũng theo ý đó: chỉ nên để khi '
              + 'các repository ghim trên profile là việc bạn làm thật.'),
          ],
        },
      ],
    },
  ],
  actions: [
    { label: 'Mở dự án của bạn', to: '/app/projects' },
  ],
  sources: [],
};

export default article;

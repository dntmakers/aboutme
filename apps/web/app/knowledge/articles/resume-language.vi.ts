import { a, b, c, type KnowledgeArticle, t } from '../types';

const article: KnowledgeArticle = {
  lead: [
    t('Hãy chọn ngôn ngữ trước khi viết dòng đầu tiên. Cách đơn giản nhất '
      + 'thường là viết theo tin tuyển dụng: tin tiếng Anh thì CV tiếng Anh, '
      + 'tin tiếng Việt thì CV tiếng Việt và vẫn giữ thuật ngữ tiếng Anh.'),
  ],
  sections: [
    {
      id: 'one-language',
      heading: 'Mỗi CV một ngôn ngữ',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Mỗi CV chỉ viết bằng một ngôn ngữ. Đừng ghép bản tiếng Việt '
              + 'và bản tiếng Anh vào cùng một trang, cũng đừng viết mỗi '
              + 'dòng hai lần bằng hai thứ tiếng.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Trang song ngữ thường dài gần gấp đôi mà không thêm thông tin '
              + 'nào, và người đọc phải bỏ qua một nửa. Tiêu đề ghép như '),
            c('Kinh nghiệm làm việc / Work Experience'),
            t(' cũng không còn là tiêu đề quen thuộc mà nhà tuyển dụng và '
              + 'phần mềm lọc hồ sơ (ATS) tìm, nên ATS có thể không nhận ra '
              + 'mục đó.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Kinh nghiệm làm việc / Work Experience\n'
            + 'Phát triển API thanh toán / Developed payment APIs',
          note: [
            t('Mỗi ý lặp lại hai lần, và tiêu đề không còn là tiêu đề chuẩn.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Kinh nghiệm làm việc\n'
            + 'Xây dựng API thanh toán bằng Go và PostgreSQL, xử lý 200.000 '
            + 'giao dịch/ngày.',
          note: [
            t('Một ngôn ngữ. Tên công nghệ vẫn giữ tiếng Anh trong câu tiếng '
              + 'Việt.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Một ngôn ngữ không có nghĩa là dịch hết thuật ngữ. CV tiếng '
              + 'Việt vẫn giữ chức danh và tên công nghệ bằng tiếng Anh; xem '
              + 'bài '),
            a(
              'Giữ thuật ngữ tiếng Anh trong CV tiếng Việt',
              '/guide/english-terms',
            ),
            t('.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Trên aboutme.vn, mỗi CV có một ngôn ngữ. Ngôn ngữ được đặt '
              + 'khi bạn tạo CV và đổi được trong trình chỉnh sửa. Ngôn ngữ '
              + 'đó quyết định chữ trong ngày tháng, như '),
            c('Hiện tại'),
            t(' hay '),
            c('Present'),
            t(', và các nhãn trên trang công khai. aboutme.vn không dịch nội '
              + 'dung của bạn.'),
          ],
        },
      ],
    },
    {
      id: 'match-the-job-post',
      heading: 'Viết theo tin tuyển dụng',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Tin tuyển dụng viết bằng ngôn ngữ nào thì bạn nên viết CV '
              + 'bằng ngôn ngữ đó. Đây thường là cách chọn đơn giản nhất. '
              + 'Bảng dưới đây gom năm tình huống hay gặp.'),
          ],
        },
        {
          kind: 'table',
          caption: 'Chọn ngôn ngữ theo nơi ứng tuyển',
          head: ['Tình huống', 'Nên viết'],
          rows: [
            [
              'Công ty product đăng tin tuyển dụng bằng tiếng Anh',
              'Hoàn toàn bằng tiếng Anh',
            ],
            [
              'Công ty nước ngoài, vị trí làm việc từ xa, hoặc nhóm làm '
              + 'việc bằng tiếng Anh',
              'Hoàn toàn bằng tiếng Anh',
            ],
            [
              'Công ty trong nước hoặc SME đăng tin bằng tiếng Việt',
              'Tiếng Việt, giữ thuật ngữ tiếng Anh',
            ],
            [
              'Doanh nghiệp nhà nước, đơn vị có vốn nhà nước, ngân hàng quốc '
              + 'doanh',
              'Tiếng Việt, giữ thuật ngữ tiếng Anh',
            ],
            [
              'Công ty outsourcing thị trường Nhật hoặc vị trí BrSE',
              'Theo ngôn ngữ của tin tuyển dụng; ghi cấp độ JLPT ở mục Ngoại '
              + 'ngữ',
            ],
          ],
        },
        {
          kind: 'note',
          runs: [
            t('CV theo mẫu Nhật (履歴書, rirekisho) là một loại hồ sơ khác và '
              + 'nằm ngoài phạm vi bài này.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Nếu bạn nộp cho cả hai nhóm công ty, đừng cố viết một bản '
              + 'dùng chung. Hãy giữ hai bản.'),
          ],
        },
      ],
    },
    {
      id: 'keep-both-versions',
      heading: 'Giữ cả hai bản',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Hai bản là hai CV riêng về cùng một người và cùng một chặng '
              + 'đường: cùng công ty, cùng mốc thời gian, cùng con số. Mỗi '
              + 'tài khoản aboutme.vn có tối đa ba CV, nên bản tiếng Việt và '
              + 'bản tiếng Anh chiếm hai trong số đó.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Giữ nguyên cấp bậc ở cả hai bản. '),
            c('Fresher'),
            t(' ở bản tiếng Việt thành '),
            c('Entry-level'),
            t(' ở bản tiếng Anh, không thành '),
            c('Junior'),
            t(', vì đổi cấp bậc tức là khẳng định một điều khác về mình.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Bản tiếng Anh cần được viết lại bằng tiếng Anh chứ không dịch '
              + 'từng chữ. Ví dụ, cùng một thành tích viết cho hai bản:'),
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Xây dựng API đặt lịch bằng Node.js và PostgreSQL, phục vụ '
            + 'hơn 10.000 lượt đặt mỗi tháng.',
          note: [
            t('Bản tiếng Việt: động từ tiếng Việt đứng đầu câu, số viết kiểu '
              + '10.000.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Built a booking API with Node.js and PostgreSQL that serves '
            + 'over 10,000 bookings a month.',
          note: [
            t('Bản tiếng Anh: câu được viết lại theo cách nói tiếng Anh, số '
              + 'viết kiểu 10,000.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Để khỏi nhập lại từ đầu, mở menu của CV trong danh sách CV '
              + 'rồi chọn '),
            b('Tạo bản tiếng Anh'),
            t(' hoặc '),
            b('Tạo bản tiếng Việt'),
            t('. aboutme.vn tạo một CV mới, chưa công khai, và giữ nguyên '
              + 'bản gốc. Tài khoản phải còn chỗ trống: nếu đã đủ ba CV, hãy '
              + 'xóa bớt một CV trước.'),
          ],
        },
        {
          kind: 'table',
          caption: 'Bản mới sao chép gì và để lại gì cho bạn',
          head: ['Phần của CV', 'Trong bản mới'],
          rows: [
            [
              'Các phần, các mục, ngày tháng đã nhập, bố cục',
              'Sao chép nguyên vẹn',
            ],
            [
              'Tiêu đề mục',
              'Đổi sang tiêu đề chuẩn của ngôn ngữ kia; tiêu đề ngoài danh '
              + 'sách chuẩn được giữ lại để bạn đọc lại',
            ],
            [
              'Định dạng ngày',
              'MM/YYYY ở bản tiếng Việt, Mon YYYY ở bản tiếng Anh',
            ],
            ['Ảnh', 'Không sao chép'],
            [
              'Dòng liên hệ Tùy chỉnh có nhãn Ngày sinh, Năm sinh hoặc Zalo',
              'Bỏ khỏi bản tiếng Anh',
            ],
            [
              'Câu chữ: phần giới thiệu, gạch đầu dòng, mô tả',
              'Giữ nguyên ngôn ngữ gốc; bạn tự viết lại',
            ],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('aboutme.vn không dịch thay bạn. Sau khi tạo, hãy viết lại '
              + 'từng câu, đổi cách viết số, và thêm lại ảnh nếu bản tiếng '
              + 'Việt cần ảnh. Bạn cũng có thể nhờ trợ lý AI mà bạn đã '),
            a('kết nối với aboutme.vn', '/guide/mcp'),
            t(' viết lại câu. Trợ lý không thể xuất bản CV.'),
          ],
        },
      ],
    },
    {
      id: 'what-changes',
      heading: 'Đổi ngôn ngữ thì đổi những gì',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Ngoài câu chữ, vài chi tiết nhỏ cũng đổi theo ngôn ngữ của CV.'),
          ],
        },
        {
          kind: 'table',
          caption: 'Khác biệt giữa hai bản',
          head: ['Chi tiết', 'CV tiếng Việt', 'CV tiếng Anh'],
          rows: [
            [
              'Định dạng ngày',
              'MM/YYYY: 03/2022 – Hiện tại',
              'Mon YYYY: Mar 2022 – Present',
            ],
            ['Cách viết số', '10.000 và 1,9 giây', '10,000 và 1.9 s'],
            ['Ảnh và năm sinh', 'Tùy nơi nhận, xem bên dưới', 'Bỏ cả hai'],
            ['Zalo', 'Có thể ghi nếu bạn dùng', 'Không ghi'],
            ['Cấp bậc mới vào nghề', 'Fresher', 'Entry-level'],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            b('Ngày tháng.'),
            t(' Nhập ngày vào ô ngày tháng của từng mục, đừng gõ vào phần mô '
              + 'tả. Đặt định dạng ngày của CV theo ngôn ngữ: '),
            c('MM/YYYY'),
            t(' cho tiếng Việt, '),
            c('Mon YYYY'),
            t(' cho tiếng Anh. Với công việc đang làm, chọn Hiện tại ở ngày '
              + 'kết thúc; trang CV sẽ ghi '),
            c('Hiện tại'),
            t(' hoặc '),
            c('Present'),
            t(' theo ngôn ngữ của CV. Nếu để '),
            c('Mon YYYY'),
            t(' trên CV tiếng Việt, ngày sẽ in ra dạng '),
            c('thg 3 2022'),
            t(': vẫn đúng, nhưng thường ít gặp hơn '),
            c('03/2022'),
            t('.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            b('Ảnh và năm sinh.'),
            t(' Với CV tiếng Anh, công ty product hoặc công ty nước ngoài, '
              + 'nên bỏ cả hai. Công ty trong nước, SME, ngân hàng hoặc cơ '
              + 'quan nhà nước có thể vẫn muốn thấy ảnh chân dung đơn giản '
              + 'và năm sinh; ở những nơi đó, CV thiếu hai thứ này có thể bị '
              + 'xem là chưa đầy đủ. Giới tính, tình trạng hôn nhân, quê '
              + 'quán và số CCCD thì bỏ ở cả hai bản. Xem thêm bài '),
            a('CV IT cần những mục nào?', '/guide/resume-sections'),
            t('.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            b('Zalo.'),
            t(' Ở bản tiếng Việt, bạn có thể thêm một dòng liên hệ có nhãn '
              + 'Zalo nếu bạn dùng Zalo và muốn nhà tuyển dụng nhắn qua đó. '
              + 'Chỉ ghi '),
            c('cùng số'),
            t(' khi số Zalo đúng là số điện thoại đang ghi trên CV. Bản '
              + 'tiếng Anh nên bỏ dòng này để phần đầu trang chỉ còn điện '
              + 'thoại, email và các liên kết nghề nghiệp. Đây là một lựa '
              + 'chọn trình bày: không có nghĩa là người đọc CV tiếng Anh '
              + 'không dùng Zalo, cũng không có nghĩa là ai viết CV tiếng '
              + 'Việt cũng phải ghi Zalo.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Quy tắc chi tiết cho từng loại thông tin nằm ở bài '),
            a(
              'Ngày tháng, học vấn, ngoại ngữ và chứng chỉ',
              '/guide/entry-details',
            ),
            t('.'),
          ],
        },
      ],
    },
  ],
  actions: [
    { label: 'Tạo CV của bạn', to: '/app/resumes' },
    { label: 'Xem mẫu CV', to: '/templates' },
  ],
  sources: [],
};

export default article;

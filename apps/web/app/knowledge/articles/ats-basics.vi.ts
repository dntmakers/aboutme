import { a, b, c, type KnowledgeArticle, t } from '../types';

const article: KnowledgeArticle = {
  lead: [
    t('ATS (applicant tracking system) là phần mềm nhà tuyển dụng dùng để '
      + 'nhận và lọc hồ sơ. Nó không nhìn CV như bạn nhìn: thứ nó lấy ra là '
      + 'chữ. Bài này nói về phần chữ đó và cách giữ cho nó đọc được.'),
  ],
  sections: [
    {
      id: 'what-a-parser-gets',
      heading: 'Parser lấy được gì từ CV',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Khi bạn nộp CV qua một cổng tuyển dụng, một parser (trình đọc '
              + 'file) rút văn bản thuần ra khỏi file theo thứ tự đọc: phần '
              + 'đầu trang trước, rồi đến nội dung. Với CV hai cột, cột bên '
              + 'có thể bị đọc sau cột chính. Tên, chức danh, tiêu đề mục, '
              + 'ngày tháng và câu chữ được giữ lại.'),
          ],
        },
        { kind: 'paragraph', runs: [t('Những thứ không phải chữ thì mất:')] },
        {
          kind: 'list',
          ordered: false,
          items: [
            [t('Thanh hoặc chấm cấp độ của kỹ năng và ngoại ngữ.')],
            [t('Biểu tượng.')],
            [t('Màu sắc.')],
            [t('Ảnh chân dung.')],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Mỗi hệ thống đọc một kiểu. Ví dụ, trang hỗ trợ của Greenhouse, '
              + 'một nhà cung cấp ATS, cho biết phần mềm của họ quét CV được '
              + 'tải lên và tự điền những trường thông tin nó nhận ra. Cũng '
              + 'theo trang đó, CV tải lên dưới dạng ảnh thay vì file tài '
              + 'liệu, hoặc CV phức tạp có bảng, đầu trang và chân trang, có '
              + 'thể chỉ đọc được một phần hoặc không đọc được; khi đó người '
              + 'tuyển dụng phải nhập thông tin bằng tay.'),
          ],
        },
        {
          kind: 'note',
          runs: [
            t('Bài này không nêu tỉ lệ CV bị ATS loại, vì chúng tôi không có '
              + 'nguồn chính thức nào cho những con số như vậy.'),
          ],
        },
      ],
    },
    {
      id: 'six-habits',
      heading: 'Sáu thói quen giữ cho CV dễ đọc',
      blocks: [
        {
          kind: 'list',
          ordered: true,
          items: [
            [
              t('Dùng tiêu đề mục phổ biến như '),
              c('Kinh nghiệm làm việc'),
              t(', '),
              c('Kỹ năng'),
              t(', '),
              c('Học vấn'),
              t('. Danh sách đầy đủ có trong bài “'),
              a('CV IT cần những mục nào?', '/guide/resume-sections'),
              t('”.'),
            ],
            [
              t('Viết mọi kỹ năng thành chữ. Một thanh cấp độ không kèm tên '
                + 'thì không có nghĩa gì với parser.'),
            ],
            [
              t('Viết từ khóa đúng như tin tuyển dụng viết: '),
              c('Node.js'),
              t(', '),
              c('PostgreSQL'),
              t(', '),
              c('Kubernetes'),
              t(', '),
              c('CI/CD'),
              t(', '),
              c('React Native'),
              t('. Lặp lại những từ chính trong các '),
              a('gạch đầu dòng', '/guide/achievement-bullets'),
              t(', nơi chúng gắn với việc bạn đã làm thật.'),
            ],
            [
              t('Giữ đủ dấu tiếng Việt. Chữ không dấu dễ bị coi là cẩu thả, '
                + 'và tìm '),
              c('Hà Nội'),
              t(' có thể không ra '),
              c('Ha Noi'),
              t('.'),
            ],
            [
              t('Không dùng emoji, không gõ ký hiệu làm gạch đầu dòng, không '
                + 'viết hoa trang trí kiểu '),
              c('★ KINH NGHIỆM ★'),
              t('.'),
            ],
            [
              t('Ngày tháng nằm ở ô ngày, thông tin liên hệ nằm ở ô liên hệ. '
                + 'Xem bài '),
              a(
                'Ngày tháng, học vấn, ngoại ngữ và chứng chỉ',
                '/guide/entry-details',
              ),
              t('.'),
            ],
          ],
        },
      ],
    },
    {
      id: 'skills-as-text',
      heading: 'Kỹ năng phải là chữ',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Mỗi kỹ năng là một tên công nghệ chính xác, viết thành một '
              + 'mục riêng.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Go\nPostgreSQL\nKafka\nDocker\nKubernetes',
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Backend (Go/Java/Node...)\nDatabase các loại\nKỹ năng làm '
            + 'việc nhóm',
          note: [
            t('Hai dòng đầu gộp nhiều thứ vào một mục và không nêu tên cụ '
              + 'thể. Dòng cuối không thuộc danh sách kỹ năng kỹ thuật.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Thanh cấp độ là hình vẽ. Parser bỏ qua nó và chỉ đọc phần chữ '
              + 'của mục. Nếu mẫu CV của bạn có hiện cấp độ, nên đặt từ 1 '
              + '(mới dùng trong một dự án) đến 5 (dùng hằng ngày, kèm được '
              + 'người khác). Chưa chắc thì để trống còn hơn đoán.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Ngoại ngữ cũng vậy: ghi điểm thi vào tên mục, ví dụ '),
            c('Tiếng Anh (IELTS 7.0)'),
            t(', đừng chỉ dựa vào thang cấp độ.'),
          ],
        },
      ],
    },
    {
      id: 'check-your-resume',
      heading: 'Tự kiểm tra CV của bạn',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Trên aboutme.vn, trang của mỗi mẫu có CV mẫu đều có tab '),
            b('ATS đọc được gì'),
            t('. Tab này hiện phần văn bản thuần mà parser lấy được từ CV '
              + 'mẫu: phần đầu trang, cột chính, rồi cột bên, tiêu đề mục '
              + 'viết hoa. Thanh cấp độ, biểu tượng, màu và ảnh không còn.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Tab này đọc CV mẫu, không đọc CV của bạn. Hãy dùng nó để biết '
              + 'một mẫu CV được đọc theo thứ tự nào trước khi chọn. Với '
              + 'mẫu hai cột, trang của mẫu có ghi chú rằng cột bên có '
              + 'thể bị đọc sau cột chính và gợi ý mẫu một cột '),
            a('ATS Plain', '/templates/ats-plain'),
            t(' khi bạn nộp qua cổng trực tuyến.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Sau đó soát CV của chính bạn theo đúng những gì tab đó giữ '
              + 'lại:'),
          ],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [t('Mọi tiêu đề mục đều là tiêu đề phổ biến.')],
            [t('Chức danh, tên công ty và ngày tháng nằm đúng ô của chúng.')],
            [
              t('Mọi kỹ năng và ngoại ngữ đều có tên bằng chữ; ngoại ngữ có '
                + 'điểm thi ngay trong tên.'),
            ],
            [
              t('Không có thông tin nào chỉ nằm trong hình: thanh cấp độ, '
                + 'biểu tượng hay ảnh.'),
            ],
          ],
        },
      ],
    },
  ],
  actions: [{ label: 'Xem ATS đọc gì trên một mẫu CV', to: '/templates' }],
  sources: [
    {
      label: 'Greenhouse Support: Unsuccessful resume parse (vì sao một CV '
        + 'không đọc được)',
      href: 'https://support.greenhouse.io/hc/en-us/articles/200989175-Unsuccessful-resume-parse',
    },
  ],
};

export default article;

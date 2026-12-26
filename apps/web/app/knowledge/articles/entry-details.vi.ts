import { a, b, c, type KnowledgeArticle, t } from '../types';

const article: KnowledgeArticle = {
  lead: [
    t('Ngày tháng, tên công ty, điểm ngoại ngữ, bằng cấp đều là chi tiết '
      + 'nhỏ, nhưng viết lệch một chỗ là người đọc phải đoán. Bài này đi qua '
      + 'từng loại, kèm ví dụ nên viết và nên tránh.'),
  ],
  sections: [
    {
      id: 'dates',
      heading: 'Ngày tháng',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Trên aboutme.vn, mỗi mục kinh nghiệm hay học vấn có ô ngày '
              + 'bắt đầu và ngày kết thúc riêng. CV in ngày tháng từ các ô '
              + 'đó, nên đừng gõ ngày vào phần mô tả. Chọn định dạng ngày '
              + 'theo ngôn ngữ của CV:'),
          ],
        },
        {
          kind: 'table',
          caption: 'Định dạng ngày theo ngôn ngữ CV',
          head: ['Ngôn ngữ CV', 'Định dạng ngày', 'Hiển thị'],
          rows: [
            ['Tiếng Việt', 'MM/YYYY', '03/2022 – Hiện tại'],
            ['Tiếng Anh', 'Mon YYYY', 'Mar 2022 – Present'],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Trên CV tiếng Việt, '),
            c('Mon YYYY'),
            t(' sẽ in thành '),
            c('thg 3 2022'),
            t('. Cách này không sai nhưng thường ít gặp hơn '),
            c('03/2022'),
            t('. Công việc đang làm thì chọn '),
            b('Hiện tại'),
            t(' thay cho ngày kết thúc: CV tự in '),
            c('Hiện tại'),
            t(' hoặc '),
            c('Present'),
            t(' theo ngôn ngữ của CV. Kiểu chỉ ghi năm thì nên dành cho phần '
              + 'học vấn, khi bạn đã đi làm nhiều năm.'),
          ],
        },
        { kind: 'paragraph', runs: [t('Ba kiểu gõ tay nên tránh:')] },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Từ tháng 3 năm 2022 đến nay\n2022-03 ~ now\n3/22 - nay',
        },
        { kind: 'example', verdict: 'good', text: '03/2022 – Hiện tại' },
      ],
    },
    {
      id: 'places-employers',
      heading: 'Địa điểm và tên công ty',
      blocks: [
        {
          kind: 'paragraph',
          runs: [t('Địa điểm viết thành phố trước, quốc gia sau.')],
        },
        {
          kind: 'table',
          caption: 'Cách viết địa điểm',
          head: ['Tiếng Việt', 'Tiếng Anh'],
          rows: [
            ['Hà Nội, Việt Nam', 'Hanoi, Vietnam'],
            ['TP. Hồ Chí Minh, Việt Nam', 'Ho Chi Minh City, Vietnam'],
            ['Đà Nẵng, Việt Nam', 'Da Nang, Vietnam'],
            ['Làm việc từ xa', 'Remote'],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Ở dòng liên hệ đầu CV, chỉ cần quận hoặc thành phố, ví dụ '),
            c('Cầu Giấy, Hà Nội'),
            t('. Địa chỉ nhà đầy đủ không giúp gì cho người đọc mà còn lộ '
              + 'nơi ở của bạn, nên bỏ. Nếu ứng tuyển vị trí làm việc từ xa '
              + 'cho công ty nước ngoài, nên ghi thêm múi giờ: '),
            c('Ho Chi Minh City, Vietnam (UTC+7)'),
            t('.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Tên công ty viết theo tên mọi người quen gọi. Loại hình pháp '
              + 'lý như '),
            c('Công ty CP'),
            t(', '),
            c('Công ty TNHH'),
            t(', '),
            c('JSC'),
            t(', '),
            c('Co., Ltd.'),
            t(' có thể bỏ.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Nếu không được nêu tên công ty, hãy mô tả công ty ngay trong '
              + 'ô công ty, đủ để người đọc hình dung quy mô và lĩnh vực:'),
          ],
        },
        {
          kind: 'table',
          caption: 'Mô tả công ty khi không nêu tên',
          head: ['Tiếng Việt', 'Tiếng Anh'],
          rows: [
            ['Công ty fintech khởi nghiệp', 'A fintech startup'],
            [
              'Công ty thương mại điện tử (500 nhân sự)',
              'An e-commerce company (500 staff)',
            ],
            [
              'Công ty outsourcing phần mềm thị trường Nhật',
              'A Japan-focused software outsourcing company',
            ],
            ['Ngân hàng thương mại cổ phần', 'A joint-stock commercial bank'],
          ],
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Công ty X\nConfidential\n***',
          note: [
            t('Ba cách này không cho người đọc biết gì về quy mô hay lĩnh '
              + 'vực.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Một công việc ngắn hơn một năm, hoặc một khoảng trống dài hơn '
              + 'ba tháng, nên có lý do ngắn gọn và trung thực ngay trong '
              + 'mục đó: '),
            c('(hợp đồng dự án 6 tháng)'),
            t(', '),
            c('(công ty tái cơ cấu)'),
            t('. Nhà tuyển dụng trong nước thường để ý chuyện nhảy việc, nên '
              + 'một giai đoạn ngắn không có lời giải thích dễ khiến hồ sơ '
              + 'bị loại ngay từ vòng lọc.'),
          ],
        },
      ],
    },
    {
      id: 'languages',
      heading: 'Ngoại ngữ',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Ghi tên bài thi và điểm ngay trong tên của mục ngoại ngữ. Ô '),
            b('Cấp độ'),
            t(' chỉ vẽ một thang trực quan, và ATS không đọc hình vẽ đó.'),
          ],
        },
        {
          kind: 'table',
          caption: 'Cách ghi ngoại ngữ',
          head: ['CV tiếng Việt', 'CV tiếng Anh'],
          rows: [
            ['Tiếng Anh (IELTS 7.0)', 'English (IELTS 7.0)'],
            ['Tiếng Anh (TOEIC 850)', 'English (TOEIC 850)'],
            ['Tiếng Nhật (JLPT N2)', 'Japanese (JLPT N2)'],
          ],
        },
        {
          kind: 'paragraph',
          runs: [t('Thang điểm của từng bài thi, theo chính đơn vị tổ chức:')],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [
              b('TOEIC Listening and Reading'),
              t(': tổng điểm từ 10 đến 990 (ETS).'),
            ],
            [
              b('IELTS'),
              t(': thang band từ 0 đến 9, tính theo band nguyên và nửa band '
                + '(IELTS).'),
            ],
            [b('JLPT'), t(': năm cấp độ, N5 dễ nhất và N1 khó nhất (JLPT).')],
          ],
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Tiếng Anh: Khá\nEnglish: Good',
          note: [t('Có điểm thi thì ghi điểm.')],
        },
        {
          kind: 'paragraph',
          runs: [t('Chưa thi thì mô tả bạn dùng ngoại ngữ vào việc gì:')],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Tiếng Anh (đọc tài liệu kỹ thuật, họp hằng tuần với khách '
            + 'hàng Singapore)',
        },
        {
          kind: 'paragraph',
          runs: [
            t('Tiếng Nhật quan trọng với công ty outsourcing làm thị trường '
              + 'Nhật và vị trí BrSE; các vị trí này thường cần JLPT N2 hoặc '
              + 'N1. Hãy ghi đúng trình độ hiện tại: '),
            c('JLPT N3, đang ôn N2'),
            t(' vẫn tốt hơn một dòng '),
            c('Tiếng Nhật: tốt'),
            t(' không có căn cứ.'),
          ],
        },
      ],
    },
    {
      id: 'education',
      heading: 'Học vấn',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Bằng cấp và trường là hai ô riêng. Ô bằng cấp ghi loại bằng '
              + 'trước, ngành sau.'),
          ],
        },
        {
          kind: 'table',
          caption: 'Ví dụ bằng cấp và trường (tên trường hư cấu)',
          head: ['Ô', 'Tiếng Việt', 'Tiếng Anh'],
          rows: [
            [
              'Bằng cấp',
              'Kỹ sư Công nghệ Thông tin',
              'Bachelor of Engineering in Information Technology',
            ],
            [
              'Trường',
              'Trường Đại học Kỹ thuật Sông Hồng',
              'Song Hong University of Technology',
            ],
            [
              'Bằng cấp',
              'Cử nhân Khoa học Máy tính',
              'Bachelor of Science in Computer Science',
            ],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Trong CV tiếng Anh, dùng tên tiếng Anh chính thức của trường, '
              + 'đúng như trên website của trường. Bằng '),
            c('Kỹ sư'),
            t(' thường được ghi là '),
            c('Bachelor of Engineering'),
            t('.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Sinh viên mới ra trường và thực tập sinh ghi GPA kèm thang '
              + 'điểm: '),
            c('GPA 3,4/4'),
            t(' hoặc '),
            c('GPA 8,2/10'),
            t('. Trong CV tiếng Anh, ghi con số, đừng dịch xếp loại thành '
              + 'chữ. Nên ghi GPA khi bạn xếp loại Khá trở lên. Sau khoảng '
              + 'hai năm đi làm, có thể bỏ GPA nếu ứng tuyển công ty product '
              + 'hoặc công ty nước ngoài; với ngân hàng hay cơ quan nhà nước '
              + 'thì nên giữ, vì những nơi này thường vẫn hỏi.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Về giải thưởng, người mới ra trường nên giữ một hoặc hai '
              + 'giải, viết thành gạch đầu dòng trong mục học vấn, cạnh GPA. '
              + 'Học bổng nhận nhiều kỳ tính là một giải, ghi rõ số học kỳ. '
              + 'Giải nào cũng ghi thứ hạng và phạm vi:'),
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Giải Nhì cuộc thi lập trình sinh viên cấp trường\nHọc bổng '
            + 'khuyến khích học tập, 4 học kỳ',
        },
        {
          kind: 'paragraph',
          runs: [
            t('Khi có từ ba giải khác nhau trở lên, hoặc một giải có tiếng '
              + 'và liên quan đến vị trí ứng tuyển, bạn có thể tách thành '
              + 'mục Giải thưởng riêng và không lặp lại ở học vấn.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Một đồ án tốt nghiệp ngắn cũng có thể là một gạch đầu dòng '
              + 'trong mục học vấn, kèm điểm nếu có: '),
            c('Đồ án tốt nghiệp (9,2/10): ...'),
            t('. Còn đồ án có liên kết repository thì đưa sang mục Dự án, viết '
              + 'rõ phạm vi và kết quả, và không lặp lại ở học vấn. Cách '
              + 'viết có trong bài '),
            a('Biến dự án thành bằng chứng', '/guide/projects-as-proof'),
            t('.'),
          ],
        },
      ],
    },
    {
      id: 'certificates-links',
      heading: 'Chứng chỉ và liên kết',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Chứng chỉ ghi đúng tên tiếng Anh chính thức, kể cả trong CV '
              + 'tiếng Việt:'),
          ],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [c('AWS Certified Solutions Architect – Associate')],
            [c('Certified Kubernetes Administrator (CKA)')],
            [c('ISTQB Certified Tester Foundation Level')],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Tổ chức cấp và tháng cấp có ô riêng, đừng gõ chung vào tên. '
              + 'Chứng nhận hoàn thành khóa học online thường được đánh giá '
              + 'thấp hơn một kỳ thi có giám sát, nên chỉ ghi khi nó lấp một '
              + 'khoảng trống thật. Với người chưa đi làm, một chứng chỉ '
              + 'online đúng với stack đang ứng tuyển lấp được khoảng trống '
              + 'đó; khi đã có việc hoặc có dự án mạnh hơn thì bỏ.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Liên kết đặt ở phần thông tin liên hệ, mỗi cái chọn đúng '
              + 'loại: GitHub, LinkedIn hoặc Trang web. Chỉ nên đưa liên kết '
              + 'GitHub khi các repository được ghim cho thấy việc bạn thực '
              + 'sự làm. Blog cá nhân hay slide bài nói đặt ở Trang web hoặc '
              + 'ở liên kết của dự án. Không đưa Facebook.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Zalo thì tùy ngôn ngữ CV. Trong CV tiếng Việt, nếu bạn dùng '
              + 'Zalo và muốn nhà tuyển dụng liên hệ qua đó, thêm một thông '
              + 'tin liên hệ loại Tùy chỉnh với nhãn '),
            c('Zalo'),
            t('. Chỉ ghi '),
            c('cùng số'),
            t(' khi nó trỏ đúng số điện thoại đang hiện trên CV; nếu không thì '
              + 'ghi số bạn đồng ý chia sẻ. Bản tiếng Anh bỏ dòng này để phần '
              + 'đầu chỉ còn điện thoại, email và các liên kết nghề nghiệp.'),
          ],
        },
        {
          kind: 'note',
          runs: [
            t('Đây là lựa chọn trình bày. Nó không có nghĩa là người đọc CV '
              + 'tiếng Anh không dùng Zalo, hay ứng viên nào cũng phải có '
              + 'Zalo.'),
          ],
        },
      ],
    },
  ],
  actions: [
    { label: 'Tạo CV của bạn', to: '/app/resumes' },
    { label: 'Xem mẫu CV', to: '/templates' },
  ],
  sources: [
    {
      label: 'ETS: bài thi TOEIC Listening and Reading',
      href: 'https://www.eu.ets.org/toeic/about/listening-reading.html',
    },
    {
      label: 'IELTS: cách tính điểm chi tiết',
      href: 'https://ielts.org/take-a-test/your-results/ielts-scoring-in-detail',
    },
    {
      label: 'JLPT: tóm tắt các cấp độ N1 đến N5',
      href: 'https://www.jlpt.jp/e/about/levelsummary.html',
    },
  ],
};

export default article;

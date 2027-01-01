export const locales = ["ja", "en"] as const;
export type Locale = (typeof locales)[number];
export type Feature = { title: string; text: string[] };

export type Copy = {
  lang: Locale;
  title: string;
  description: string;
  category: string;
  headline: string[];
  lead: string[];
  install: { copy: string; copied: string; byHand: string; notes: string[]; others: string };
  demo: {
    label: string;
    hint: string;
    inputLabel: string;
    suggestionsLabel: string;
    focus: string[];
    backlog: string[];
    newTask: string;
    notHere: string;
  };
  why: { title: string; reason: string[]; questions: string[]; decision: string[] };
  features: { title: string; limit: Feature; backlog: Feature; choice: Feature; fireworks: Feature; ai: Feature; anywhere: Feature };
  notDoing: { title: string; items: string[]; note: string };
  commands: { title: string; items: { label: string; command: string }[] };
  faq: { title: string; items: { question: string; answer: string }[] };
  closing: string;
  footerNote: string;
  darkMode: string;
  ogLocale: string;
  ogImageAlt: string;
  otherLanguage: string;
};

export const copy: Record<Locale, Copy> = {
  ja: {
    lang: "ja",
    title: "surukoto|無料のtodo CLI",
    description: "やらないことを、自分で決める。今やるのは3つまで。WIP制限のある、無料でオープンソースのtodo CLI。macOSとLinuxで使えます。",
    category: "WIP制限のある、無料のtodo CLI",
    headline: ["やらないことを、", "自分で決める。"],
    lead: ["今やるのは、3つまで。", "だから、今やるべきことがはっきりする。"],
    install: {
      copy: "コマンドをコピー",
      copied: "コピーしました",
      byHand: "選んでコピー",
      notes: ["macOS・Linux、IntelでもARMでも", "オープンソース(MIT)・macOS版はAppleの公証済み・タスクは手元にだけ保存"],
      others: "ほかの入れ方",
    },
    demo: {
      label: "surukotoを試す",
      hint: "FOCUSは、もういっぱい。もう1つ選んでみてください。",
      inputLabel: "コマンド",
      suggestionsLabel: "試せるコマンド",
      focus: ["資料を作る", "請求書を送る", "メールを返す"],
      backlog: ["部屋を片付ける", "歯医者を予約する"],
      newTask: "牛乳を買う",
      notHere: "ここでは試せません。使えるのは list、add、promote、demote、complete です。",
    },
    why: {
      title: "なぜ、3つまで?",
      reason: ["3つしか選べないと、選ぶ前に考えることになる。"],
      questions: ["今やるべきなのは、どれ?", "やらなくてもいいのは、どれ?"],
      decision: ["surukotoは、優先度を付けません。", "決めるのは、自分です。"],
    },
    features: {
      title: "選んで、片付けて、終わり。",
      limit: { title: "いっぱいなら、止めてくれる。", text: ["上限まで選ぶと、次は選べない。", "1つ終わらせると、1つ空く。"] },
      choice: { title: "上限は、変えられる。", text: ["初めは3つ。1つだけにもできる。", "0にすると、上限はなくなる。"] },
      backlog: { title: "選ばない、も選べる。", text: ["今やらないものは、BACKLOGに置いておく。", "やらなくていいものは、消してしまう。"] },
      fireworks: { title: "終わらせるたび、花火。", text: ["小さなタスクでも、ちゃんと祝う。", "次の1つに、手が伸びる。"] },
      ai: { title: "AIにも、同じ上限。", text: ["Claude Codeなどが、読んで、足して、動かせる。", "FOCUSがいっぱいなら、AIでも止まる。"] },
      anywhere: { title: "どこで打っても、同じリスト。", text: ["フォルダごとに分かれない。", "ファイルの置き場所にも、悩まない。"] },
    },
    notDoing: {
      title: "surukotoも、やらないことを決めた。",
      items: ["期限", "リマインダー", "優先度", "タグ", "プロジェクト", "端末間の同期", "チームでの共有"],
      note: "予定は、カレンダーの仕事です。surukotoは、今やることだけを。",
    },
    commands: {
      title: "使い方",
      items: [
        { label: "足す", command: 'suru add "資料を作る"' },
        { label: "見る", command: "suru list" },
        { label: "今やる分に選ぶ", command: "suru promote 4" },
        { label: "1番にする", command: "suru promote --top 4" },
        { label: "終わらせる", command: "suru complete 1" },
        { label: "やっぱり後にする", command: "suru demote 1" },
        { label: "やらないと決める", command: "suru delete 5" },
        { label: "上限を1つにする", command: "suru config focus.limit 1" },
      ],
    },
    faq: {
      title: "よくある質問。",
      items: [
        { question: "WIP制限って?", answer: "同時に進める数に、上限を付けることです。カンバンでよく使われる考え方を、自分のtodoで使えます。" },
        { question: "無料ですか?", answer: "無料です。すべての機能を使えます。" },
        { question: "タスクは、どこかに送られますか?", answer: "surukotoは送りません。手元のファイルに保存します。AIをつないだ時は、AIが読んだタスクが、そのAIのサービスに渡ります。" },
        { question: "どこで動きますか?", answer: "macOSとLinuxで動きます。Windows版はありません。" },
        { question: "終わらせたタスクは、戻せますか?", answer: "戻せません。suru list --done で見返せます。" },
        { question: "なんて読むの?", answer: "スルコト。打つのは、suru(する)だけです。" },
      ],
    },
    closing: "次に、やることが溜まった時に。",
    footerNote: "surukotoは、すること。",
    darkMode: "ダークモード",
    ogLocale: "ja_JP",
    ogImageAlt: "「やらないことを、自分で決める。」という見出しと、4つ目のタスクを選ぼうとして止められたターミナル",
    otherLanguage: "English",
  },
  en: {
    lang: "en",
    title: "surukoto · A free todo CLI",
    description: "Decide what not to do. Three tasks at a time, no more. A free, open-source todo CLI with a WIP limit, for macOS and Linux.",
    category: "A free todo CLI with a WIP limit",
    headline: ["Decide what", "not to do."],
    lead: ["Three tasks at a time. No more.", "So what you need to do now is clear."],
    install: {
      copy: "Copy the command",
      copied: "Copied",
      byHand: "Copy by hand",
      notes: ["macOS and Linux, Intel or ARM", "Open source (MIT) · Notarized by Apple on macOS · Tasks stay on your machine"],
      others: "Other ways to install",
    },
    demo: {
      label: "Try surukoto",
      hint: "FOCUS is full. Try to pick one more.",
      inputLabel: "Command",
      suggestionsLabel: "Commands to try",
      focus: ["Write the report", "Send the invoice", "Reply to Aki"],
      backlog: ["Tidy the desk", "Book the dentist"],
      newTask: "Buy milk",
      notHere: "Not here. Try list, add, promote, demote or complete.",
    },
    why: {
      title: "Why only three?",
      reason: ["When you can pick only three, you have to think first."],
      questions: ["What do I need to do now?", "What can I leave undone?"],
      decision: ["surukoto doesn’t rank your tasks.", "You decide."],
    },
    features: {
      title: "Pick, finish, done.",
      limit: { title: "Full means full.", text: ["At the limit, you can’t pick another.", "Finish one, and one place opens."] },
      choice: { title: "Change the limit.", text: ["It starts at three. Make it just one.", "Set it to 0 for no limit."] },
      backlog: { title: "Choose not to.", text: ["Leave what can wait in BACKLOG.", "Delete what you don’t need to do."] },
      fireworks: { title: "Fireworks, every time.", text: ["Even the small tasks count.", "Makes you reach for the next one."] },
      ai: { title: "The same limit for your AI.", text: ["Claude Code and others can read, add and move tasks.", "When FOCUS is full, it stops them too."] },
      anywhere: { title: "The same list, anywhere.", text: ["It isn’t split by folder.", "No file to keep track of."] },
    },
    notDoing: {
      title: "surukoto chose what not to do, too.",
      items: ["Due dates", "Reminders", "Priorities", "Tags", "Projects", "Sync", "Sharing"],
      note: "Dates are your calendar’s job. surukoto is for what you do now.",
    },
    commands: {
      title: "How to use it",
      items: [
        { label: "Add", command: 'suru add "Write the report"' },
        { label: "Look", command: "suru list" },
        { label: "Pick for now", command: "suru promote 4" },
        { label: "Make it number 1", command: "suru promote --top 4" },
        { label: "Finish", command: "suru complete 1" },
        { label: "Leave for later", command: "suru demote 1" },
        { label: "Decide not to do it", command: "suru delete 5" },
        { label: "Set the limit to 1", command: "suru config focus.limit 1" },
      ],
    },
    faq: {
      title: "Questions.",
      items: [
        { question: "What is a WIP limit?", answer: "A cap on how many things you have in progress at once. It’s a common idea in Kanban, here for your own todo list." },
        { question: "Is it free?", answer: "Yes. Every feature is free to use." },
        { question: "Are my tasks sent anywhere?", answer: "surukoto sends nothing. It keeps them in a file on your machine. If you connect an AI, the tasks it reads go to that AI’s service." },
        { question: "Where does it run?", answer: "On macOS and Linux. There is no Windows version." },
        { question: "Can I undo a finished task?", answer: "No. You can look back at it with suru list --done." },
        { question: "What does the name mean?", answer: "Surukoto is Japanese for “things to do”. You only type suru, which means “do”." },
      ],
    },
    closing: "For the next time it piles up.",
    footerNote: "surukoto: things to do, in Japanese.",
    darkMode: "Dark mode",
    ogLocale: "en_US",
    ogImageAlt: "The headline “Decide what not to do.” beside a terminal that refuses a fourth task",
    otherLanguage: "日本語",
  },
};

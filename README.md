<p align="center"><img src="docs/logo.png" width="200" alt="Venus's logo: a violet planet wrapped in swirling clouds, with a speaker of violet glass"></p>

# Venus

**Highlight any text, and Venus reads it to you.** For Windows and Android. On a PC the voices run on your own computer: no account, no subscription, and nothing you have read to you is sent anywhere.

Venus is part of the [Nox Requiem solar system](https://nox-requiem.github.io) of apps.

> **Public beta.** Venus works, but it's new. Expect rough edges, and please [report what you find](https://github.com/AuroraDizon/Venus/issues).

![Venus reading a story, with the word being said lit up and the violet planet beside it](docs/reading.jpg)

## What it does

- **Reads what you highlight,** in any program. Press **Ctrl + Alt + R**, or the little Venus that appears beside your text. The same shortcut pauses and goes on.
- **Reads books in your browser.** Put the pointer on a word and press **Ctrl + Alt + E**. Venus reads from there, marks each word on the page, and turns the page when there's a "Next page" button, as in Google Play Books. Windows only.
- **36 voices on a PC,** a British man to begin with, from half speed to three times as fast.
- **Lights up each word** as it reads, in one color, and its sentence in another, which helps when you're learning English. Choose the colors yourself. Click one to go there, or to change it, everywhere in the text if you like.
- **A mini player** that floats above your other programs, or just the planet, when you want it out of the way.
- **Keeps a text when you press Save,** and only then.
- **Exports** the text as Word, PDF or plain text, and on a PC the reading as an MP3.
- **Looks the way you like:** sixteen themes, any color of your own, and a planet of moving clouds you can turn with the mouse.

<p align="center"><img src="docs/mini.png" width="640" alt="The mini player, with the sentence being read above its buttons, and beside it the planet alone"></p>

| | |
|---|---|
| ![The voices to choose from](docs/voices.jpg) | ![The themes and your own colors](docs/themes.jpg) |
| **Choose who reads,** and listen to each first | **Sixteen themes,** or your own colors |

## Get it

**Windows**

1. Download **Venus.exe** from [the newest release](https://github.com/AuroraDizon/Venus/releases/latest) and put it in a folder of your own. It's the only file you need.
2. Open it. Windows may say it doesn't know the program yet: choose **More info**, then **Run anyway**.
3. The first time, Venus fetches its voices (366 MB). After that it works without the internet.

You need 64-bit Windows 10 or 11, with Microsoft Edge or Google Chrome. A graphics card isn't needed. Closing the window closes Venus. To have it read what you highlight without its window, turn on **Stay by the clock** in Settings, or **Start with Windows** to have it there every day.

**Android 8 and newer**

<img src="docs/phone.jpg" width="250" align="right" alt="Venus on a phone, reading">

1. Download **Venus.apk** from [the newest release](https://github.com/AuroraDizon/Venus/releases/latest) on your phone, open it, and allow the installation when Android asks.
2. Highlight text in any app and choose **Read with Venus**. It may be behind the three dots of that menu. You can also share text to Venus, or paste it.

**A floating planet,** if you turn it on: a small Venus that stays above your other apps. Tap the planet and choose "Read from where I tap", then tap a word in any app: Venus reads from there and scrolls on by itself. Or copy some text and choose "Read what I copied". While it reads, tap the planet for pause, speed, save and the words. Android asks once whether Venus may display over other apps. Reading from a tap also needs Venus allowed under Accessibility, because it has to see the text on the screen. Venus looks only when you choose it, and again to go on when that text is finished, and it has no access to the internet.

It goes on with the screen off, with buttons in the notification. It uses the voices of your phone, so they differ from the ones on a PC. Venus itself has no access to the internet there; voices marked "uses the internet" send the text to their maker.

Venus doesn't update itself yet: look here for new versions. A new one takes over from the old one and keeps your texts and settings.

## Good to know

- The voices speak English.
- Windows doesn't let Venus see into programs that run as administrator.
- Some online books, such as Kindle's, are shown as pictures. Venus can't read those yet.
- Scanned pages and photos have no text in them to highlight, so it can't read those.
- On a PC the lit word is a close guess. On a phone the voice tells.
- To see what you highlighted, Venus asks the program to copy it, then puts back what you had copied before.

## Licenses

Venus's own code is [MIT licensed](LICENSE). The voices are [Kokoro](https://huggingface.co/hexgrad/Kokoro-82M) (Apache 2.0), through [sherpa-onnx](https://github.com/k2-fsa/sherpa-onnx). Venus.exe as a whole is under the [GPL 3](GPL-3.txt), because eSpeak NG is inside it. [LICENSES.txt](LICENSES.txt) has the whole list, and [BUILDING.md](BUILDING.md) tells how to build it.

Made by **Nox Requiem**. Say hello on [Discord](https://discord.gg/v7X4qz9tAx).

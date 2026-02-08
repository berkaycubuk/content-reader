# Content Reader

Content Reader is a website content to audio generator. It uses Kokoro TTS to generate the audio and serves it back. This tool is accepting a web page URL and then it generates a mp3 file for this page. Currently it is a CLI tool. 

Use golang to build the cli tool.

Use http://localhost:8880/openapi.json for the kokoro tts api.

## Sample links to test:

- https://steipete.me/posts/just-talk-to-it
- https://simonwillison.net/2026/Feb/7/claude-fast-mode/#atom-everything
- https://en.wikipedia.org/wiki/Go_(programming_language)

## Usage Example

`content-reader https://steipete.me/posts/just-talk-to-it` and this should generate an mp3 file as a result.

## Kokoro Details

Use `af_heart` for the voice.

## Issues

- [ ] heading titles are missing in the generated audio (some of them are missing some of them are working)

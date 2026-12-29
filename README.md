# Reddit Gallery DL

Paste a Reddit link, get the post's photos and videos — one at a time or all in a ZIP.

**Live demo:** https://reddit-gallery-dl.onrender.com

No Reddit login or API key needed.

## It handles

- Multi-image galleries, GIFs, and Reddit-hosted video
- MP4 renditions of animated posts when Reddit has one
- Individual downloads or one ZIP per post
- Lookup fallbacks: if one way of finding a post is blocked, it tries another
- Light and dark themes, and a layout that fits a phone

## Run it

With Go 1.27 or newer:

```bash
go run .
```

Open <http://localhost:5000>. Or use Docker:

```bash
docker build -t reddit-gallery-dl .
docker run -p 5000:5000 reddit-gallery-dl
```

Set `PORT` if 5000 is taken.

## Details

- Media streams straight from Reddit's CDN; the server stores nothing, and only
  ever fetches from Reddit's own media hosts.
- The free Render demo naps when idle, so a first visit may take a few seconds.

MIT licensed — see [LICENSE](LICENSE).

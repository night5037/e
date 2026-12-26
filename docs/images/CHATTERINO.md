# Step 52 · Chatterino image uploads

Run the RageGPT image service on the same computer as Chatterino. This is a local test. Other viewers cannot open these links. Keep the result out of Twitch chat.

## Connect Chatterino

Open **Settings → External Tools → Image Uploader**. Record any current settings so you can restore them. Set the following values and enable the uploader.

| Setting | Value |
| --- | --- |
| Request URL | `http://127.0.0.1:37991/upload` |
| Form field | `file` |
| Extra headers | `Authorization: Bearer YOUR_TOKEN` |
| Image link | `{url}` |
| Deletion link | `{delete_url}` |

Replace only `YOUR_TOKEN` with the local image service token. Keep the space after `Bearer`. Never put your Twitch credentials here. Clear the header before switching to a different upload service.

## Test without sending a message

1. Drag a small, non-sensitive PNG, JPEG or GIF into the Chatterino input, or paste an image. The service accepts up to 5 MiB and 12 megapixels per image.
2. Copy the resulting local URL into a browser on the same computer. Clear the chat draft without sending it.
3. Open the private deletion link in the browser. Opening the page should leave the image intact. Confirm deletion and reload the original image URL to check that it is gone.

Treat the deletion link as a password for that image. Keep it and the Extra headers field out of screenshots and logs. If uploads stop after you rotate the image service token, update the header.

[Chatterino image uploader reference](https://wiki.chatterino.com/Image%20Uploader/)

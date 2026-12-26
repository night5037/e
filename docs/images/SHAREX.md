# Step 53 · ShareX image uploads

[RageGPT.sxcu](RageGPT.sxcu) is a local image uploader for ShareX. Run the RageGPT image service on this computer first. The resulting links work only on this computer.

## Import and test

1. Note your current ShareX image destination. Importing an uploader can switch that destination. Pause automatic uploads while configuring it.
2. Download the raw `RageGPT.sxcu` file and double-click it to import. In the ShareX custom uploader settings, select **RageGPT (local images)**.
3. Check that the request URL is `http://127.0.0.1:37991/upload`. In **Headers**, replace `YOUR_TOKEN` in the Authorization value with the image service token. Keep the word `Bearer` and the space after it. Save the settings locally. Leave the repository template unchanged.
4. Select the imported uploader as your image destination and manually upload a small, non-sensitive PNG, JPEG or GIF. The maximum input is 5 MiB and 12 megapixels. Open the returned image URL locally.
5. Open the private deletion URL in your browser and confirm deletion. Reload the image URL to verify removal. Restore your usual ShareX destination when finished.

The template uses multipart field `file` and reads `url` and `delete_url` from the JSON response. Keep deletion links and configured ShareX exports private. After rotating the image service token, update the saved header. Never enter Twitch credentials here.

[ShareX custom uploader reference and SXCU schema](https://getsharex.com/docs/custom-uploader)

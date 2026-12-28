# Receive notifications on the phone

> For the project owner. Steps to connect the ntfy app on the phone to the bot's topic.

The bot publishes to `https://ntfy.sh/<topic>`. The topic is built into the binary. You do not need to run ntfy on your own server, and you do not need an ntfy account for a public topic.

1. Start the bot and find the topic in its first log line:
   ```
   level=INFO msg=watching dates=[…] topic=<topic> ...
   ```
   Copy only the value after `topic=`.
2. Install the **ntfy** app on the phone: Play Store or F-Droid on Android, App Store on iOS.
3. Open the app and add a subscription. On Android, tap the **+** button. On iOS, tap **Subscribe to topic**.
4. Enter the topic name exactly as the bot printed it. Leave the server as `https://ntfy.sh`.
5. Tap **Subscribe**. The topic now appears in the app's subscription list.

Test it from a computer with `curl -d "test" https://ntfy.sh/<topic>`. The phone must show the message. If it does not, check that the topic name matches exactly and that notifications are allowed for the app.

Delivery time depends on the phone, not on the bot. The bot sends each push with high priority, so Firebase (FCM) on Android tries to wake the phone even in Doze mode. Without **instant delivery** in the Android app, a push can still arrive late when the phone is idle: minutes, or sometimes longer. With **instant delivery**, the app keeps a connection open to the server and the push arrives in seconds, at the cost of more battery use. The F-Droid build always uses instant delivery. On iOS, push delivery can be slower.

A public topic is only a name: anyone who knows it can read or publish to it. The topic is part of the bot's source, so keep the repository private. For a protected topic on ntfy.sh you need a paid ntfy account and must set `NTFY_TOKEN` in the environment.

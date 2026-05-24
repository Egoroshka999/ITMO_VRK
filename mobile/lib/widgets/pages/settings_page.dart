import 'package:flutter/material.dart';

class SettingsPage extends StatefulWidget {
  @override
  _SettingsPageState createState() => _SettingsPageState();
}

class _SettingsPageState extends State<SettingsPage> {
  bool _isDarkMode = false;
  bool _notificationsEnabled = true;

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: Text('Настройки'),
        backgroundColor: Colors.green,
      ),
      body: Column(
        children: [
          SwitchListTile(
            title: Text('Тёмная тема'),
            subtitle: Text('Переключить на тёмный режим'),
            value: _isDarkMode,
            onChanged: (value) {
              setState(() {
                _isDarkMode = value;
              });
            },
            secondary: Icon(Icons.brightness_6, color: Colors.green),
          ),
          Divider(),
          SwitchListTile(
            title: Text('Уведомления'),
            subtitle: Text('Получать уведомления о заказах и акциях'),
            value: _notificationsEnabled,
            onChanged: (value) {
              setState(() {
                _notificationsEnabled = value;
              });
            },
            secondary: Icon(Icons.notifications, color: Colors.green),
          ),
        ],
      ),
    );
  }
}

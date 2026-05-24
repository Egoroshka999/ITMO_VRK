import 'package:flutter/material.dart';

class SupportPage extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: Text('Поддержка'),
        backgroundColor: Colors.green,
      ),
      body: Column(
        children: [
          ListTile(
            leading: Icon(Icons.telegram, color: Colors.blue),
            title: Text('Telegram'),
          ),
          ListTile(
            leading: Icon(Icons.message, color: Colors.green),
            title: Text('WhatsApp'),
          ),
          ListTile(
            leading: Icon(Icons.public, color: Colors.blueAccent),
            title: Text('ВКонтакте'),
          ),
          ListTile(
            leading: Icon(Icons.email, color: Colors.red),
            title: Text('Email: support@example.com'),
          ),
          ListTile(
            leading: Icon(Icons.phone, color: Colors.green),
            title: Text('Телефон: +7 (900) 123-45-67'),
          ),
        ],
      ),
    );
  }
}

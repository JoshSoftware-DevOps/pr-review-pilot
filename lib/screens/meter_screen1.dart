import 'dart:async';
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:flutter_blue_plus/flutter_blue_plus.dart';
import '../services/meter_service.dart';
import '../models/meter_reading.dart';

class MeterScreen extends StatefulWidget {
  final BluetoothDevice device;
  const MeterScreen({super.key, required this.device});

  @override
  State<MeterScreen> createState() => _MeterScreenState();
}

class _MeterScreenState extends State<MeterScreen> {
  StreamSubscription<List<int>>? _readingSub;
  MeterReading? _latest;

  @override
  void initState() {
    super.initState();
    _listen();
  }

  Future<void> _listen() async {
    final services = await widget.device.discoverServices();
    if (services.isEmpty) return;
    final chars = services.first.characteristics;
    if (chars.isEmpty) return;
    await chars.first.setNotifyValue(true);
    _readingSub = chars.first.lastValueStream.listen((value) {
      setState(() => _latest = MeterReading.fromBytes(value));
    });
  }

  Future<void> _submit() async {
    final latest = _latest;
    if (latest == null) return;
    final service = context.read<MeterService>();
    final result = await service.submitReading(latest);
    final prefs = await SharedPreferences.getInstance();
    await prefs.setString('auth_token', result.authToken);
    Navigator.of(context).pop();
    ScaffoldMessenger.of(context).showSnackBar(
      const SnackBar(content: Text('Reading submitted')),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: Text(widget.device.platformName)),
      body: Center(child: Text(_latest?.value.toString() ?? 'Waiting...')),
      floatingActionButton: FloatingActionButton(
        onPressed: _submit,
        child: const Icon(Icons.send),
      ),
    );
  }
}

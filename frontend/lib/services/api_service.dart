import 'dart:convert';
import 'package:http/http.dart' as http;
import '../models/item.dart';

class ApiService {
  // For web: use localhost or your server IP
  // For mobile: use 10.0.2.2 for Android emulator or your computer's IP
  static const String baseUrl = 'http://localhost:8080/api';

  // Helper method to get the correct base URL based on platform
  static String getBaseUrl() {
    // You can customize this based on your environment
    return baseUrl;
  }

  Future<List<Item>> getItems() async {
    final response = await http.get(Uri.parse('${getBaseUrl()}/items'));

    if (response.statusCode == 200) {
      List<dynamic> body = json.decode(response.body);
      return body.map((dynamic item) => Item.fromJson(item)).toList();
    } else {
      throw Exception('Failed to load items');
    }
  }

  Future<Item> createItem(String title, String description) async {
    final response = await http.post(
      Uri.parse('${getBaseUrl()}/items'),
      headers: {'Content-Type': 'application/json'},
      body: json.encode({
        'title': title,
        'description': description,
      }),
    );

    if (response.statusCode == 201) {
      return Item.fromJson(json.decode(response.body));
    } else {
      throw Exception('Failed to create item');
    }
  }

  Future<void> deleteItem(int id) async {
    final response = await http.delete(
      Uri.parse('${getBaseUrl()}/items/$id'),
    );

    if (response.statusCode != 204) {
      throw Exception('Failed to delete item');
    }
  }
}

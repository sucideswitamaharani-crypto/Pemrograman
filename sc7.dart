void main() {
  // LIST
  print('=== LIST ===');

  List<String> buah = ['Apel', 'Pisang', 'Jeruk'];

  print('Semua buah: $buah');
  print('Buah pertama: ${buah[0]}');

  // Menambah data
  buah.add('Mangga');
  print('Setelah ditambah: $buah');

  // Menghapus data
  buah.remove('Pisang');
  print('Setelah dihapus: $buah');

  // Menampilkan isi List
  for (var item in buah) {
    print(item);
  }

  // MAP
  print('\n=== MAP ===');

  Map<String, int> umur = {
    'Suci': 18,
    'Novi': 18,
    'Hasna': 18,
  };

  print('Data umur: $umur');
  print('Umur Suci: ${umur['Rara']}');

  // Menambah data
  umur['Adnan'] = 20;

  // Mengubah data
  umur['Ica'] = 19;

  // Menghapus data
  umur.remove('Fika');

  print('Data setelah diubah: $umur');

  print('Apakah Celsi ada? ${umur.containsKey('Celsi')}');

  // SET
  print('\n=== SET ===');

  Set<String> warna = {
    'Merah',
    'Biru',
    'Hijau',
    'Pink'
  };

  print('Data warna: $warna');

  // Menambah data
  warna.add('Kuning');

  // Menghapus data
  warna.remove('Biru');

  print('Setelah diubah: $warna');

  // UNION DAN INTERSECTION
  print('\n=== UNION DAN INTERSECTION ===');

  Set<int> angkaA = {1, 2, 3};
  Set<int> angkaB = {3, 4, 5};

  print('Union: ${angkaA.union(angkaB)}');
  print('Intersection: ${angkaA.intersection(angkaB)}');
}
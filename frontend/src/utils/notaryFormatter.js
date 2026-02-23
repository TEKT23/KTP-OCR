export const numberToWordsID = (number) => {
    const units = ["", "satu", "dua", "tiga", "empat", "lima", "enam", "tujuh", "delapan", "sembilan", "sepuluh", "sebelas"];

    if (number === 0) return "nol";

    if (number < 12) return units[number];
    if (number < 20) return numberToWordsID(number - 10) + " belas";
    if (number < 100) return numberToWordsID(Math.floor(number / 10)) + " puluh" + (number % 10 > 0 ? " " + units[number % 10] : "");
    if (number < 200) return "seratus" + (number % 100 > 0 ? " " + numberToWordsID(number % 100) : "");
    if (number < 1000) return units[Math.floor(number / 100)] + " ratus" + (number % 100 > 0 ? " " + numberToWordsID(number % 100) : "");
    if (number < 2000) return "seribu" + (number % 1000 > 0 ? " " + numberToWordsID(number % 1000) : "");
    if (number < 1000000) return numberToWordsID(Math.floor(number / 1000)) + " ribu" + (number % 1000 > 0 ? " " + numberToWordsID(number % 1000) : "");

    return number.toString(); // Fallback for unusually large numbers
};

export const formatNotaryDate = (dateString) => {
    // Expected format: YYYY-MM-DD
    if (!dateString) return "";

    const parts = dateString.split("-");
    if (parts.length !== 3) return dateString;

    const year = parseInt(parts[0], 10);
    const month = parseInt(parts[1], 10);
    const day = parseInt(parts[2], 10);

    const monthNames = [
        "", "Januari", "Februari", "Maret", "April", "Mei", "Juni",
        "Juli", "Agustus", "September", "Oktober", "November", "Desember"
    ];

    const dayStr = String(day).padStart(2, '0');
    const dayWords = numberToWordsID(day);
    const monthName = monthNames[month];
    const yearWords = numberToWordsID(year);

    return `${dayStr} (${dayWords}) ${monthName} ${year} (${yearWords})`;
};

export const generateNotaryParagraph = (parsed) => {
    if (!parsed) return "";

    const salutation = parsed.salutation || "Tuan/Nyonya";
    const nama = parsed.nama || "[NAMA]";
    const tempat_lahir = parsed.tempat_lahir || "[TEMPAT LAHIR]";
    const tglWords = parsed.tanggal_lahir ? formatNotaryDate(parsed.tanggal_lahir) : "[TANGGAL LAHIR]";
    const pekerjaan = parsed.pekerjaan || "[PEKERJAAN]";
    const kewarganegaraan = parsed.kewarganegaraan || "Warga Negara Indonesia";
    const alamat = parsed.alamat || "[ALAMAT]";
    const kelurahan_desa = parsed.kelurahan_desa || "[KELURAHAN/DESA]";
    const kecamatan = parsed.kecamatan || "[KECAMATAN]";

    let kotaKabStr = "";
    if (parsed.tipe_kota && parsed.kota_kab) {
        kotaKabStr = `${parsed.tipe_kota} ${parsed.kota_kab}`;
    } else if (parsed.kota_kab) {
        kotaKabStr = parsed.kota_kab;
    } else {
        kotaKabStr = "[KOTA/KABUPATEN]";
    }

    const provinsi = parsed.provinsi || "[PROVINSI]";
    const nik = parsed.nik || "[NIK]";

    return `${salutation} ${nama}, lahir di ${tempat_lahir}, pada tanggal ${tglWords}, ${pekerjaan}, ${kewarganegaraan}, bertempat tinggal di ${alamat}, Kelurahan/Desa ${kelurahan_desa}, Kecamatan ${kecamatan}, ${kotaKabStr}, Provinsi ${provinsi}, Pemegang Kartu Tanda Penduduk dengan Nomor:${nik}`;
};

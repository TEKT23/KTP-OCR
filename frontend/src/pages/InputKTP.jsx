import { useState, useRef } from 'react'
import toast from 'react-hot-toast'
import ImageDropzone from '../components/Dropzone'
import { scanKTP } from '../api/api'
import { generateNotaryParagraph } from '../utils/notaryFormatter'
import { HiOutlineDocumentSearch, HiOutlineDocumentDuplicate } from 'react-icons/hi'

function InputKTP() {
    const [file, setFile] = useState(null)
    const [preview, setPreview] = useState(null)
    const [scanning, setScanning] = useState(false)
    const [generatedText, setGeneratedText] = useState('')

    const textareaRef = useRef(null)

    const handleFileSelect = (selectedFile) => {
        setFile(selectedFile)
        setPreview(URL.createObjectURL(selectedFile))
        setGeneratedText('')
    }

    const handleScan = async () => {
        if (!file) {
            toast.error('Pilih file KTP terlebih dahulu')
            return
        }

        setScanning(true)
        try {
            const response = await scanKTP(file)
            if (response.success && response.data.parsed) {
                const parsed = response.data.parsed

                // Set salutation dynamically based on parsed gender (Jenis Kelamin)
                if (!parsed.salutation) {
                    if (parsed.jenis_kelamin === "LAKI-LAKI") {
                        parsed.salutation = "Tuan";
                    } else if (parsed.jenis_kelamin === "PEREMPUAN") {
                        parsed.salutation = "Nyonya";
                    } else {
                        parsed.salutation = "Tuan/Nyonya";
                    }
                }

                const notaryText = generateNotaryParagraph(parsed)
                setGeneratedText(notaryText)
                toast.success('Teks Notaris Berhasil Dibuat!')
            } else {
                toast.error(response.message || 'Gagal memindai KTP')
            }
        } catch (error) {
            const message = error.response?.data?.message || 'Gagal memindai KTP. Periksa koneksi Anda.'
            toast.error(message)
        } finally {
            setScanning(false)
        }
    }

    const handleCopy = () => {
        if (!generatedText) return;
        navigator.clipboard.writeText(generatedText)
            .then(() => toast.success('Teks berhasil disalin ke clipboard!'))
            .catch(() => toast.error('Gagal menyalin teks.'));
    }

    return (
        <div>
            {/* Page Header */}
            <div className="flex items-center gap-4 mb-8">
                <div>
                    <h2 className="text-2xl font-bold text-gray-900 tracking-tight">Generator Teks KTP Notaris</h2>
                    <p className="text-sm text-gray-500 mt-0.5">Upload foto KTP untuk otomatis menghasilkan format kalimat akta.</p>
                </div>
            </div>

            <div className="grid grid-cols-1 lg:grid-cols-2 gap-8">
                {/* Left: Upload & Scan */}
                <div className="space-y-6">
                    <div className="card p-6">
                        <h3 className="text-base font-semibold text-gray-900 mb-4">Upload Foto KTP</h3>
                        <ImageDropzone onFileSelect={handleFileSelect} preview={preview} />

                        <button
                            onClick={handleScan}
                            disabled={!file || scanning}
                            className="btn-primary w-full mt-4 gap-2"
                        >
                            {scanning ? (
                                <>
                                    <div className="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin" />
                                    Menganalisis KTP...
                                </>
                            ) : (
                                <>
                                    <HiOutlineDocumentSearch className="w-5 h-5" />
                                    Generate Teks Notaris
                                </>
                            )}
                        </button>
                    </div>
                </div>

                {/* Right: Generated Text Result */}
                <div className="card p-6 flex flex-col">
                    <div className="flex justify-between items-center mb-4">
                        <h3 className="text-base font-semibold text-gray-900">Hasil Render Teks</h3>
                        <button
                            onClick={handleCopy}
                            disabled={!generatedText}
                            className="text-sm flex items-center gap-1 text-primary-600 hover:text-primary-700 bg-primary-50 px-3 py-1.5 rounded-lg disabled:opacity-50 transition-colors"
                        >
                            <HiOutlineDocumentDuplicate className="w-4 h-4" />
                            Salin Teks
                        </button>
                    </div>

                    <div className="flex-1 relative">
                        <textarea
                            ref={textareaRef}
                            value={generatedText}
                            onChange={(e) => setGeneratedText(e.target.value)}
                            placeholder="Teks format Notaris akan muncul di sini setelah scan..."
                            className="w-full h-full min-h-[300px] p-4 bg-gray-50 border border-gray-200 rounded-xl text-gray-800 focus:ring-2 focus:ring-primary-500/20 focus:border-primary-500 transition-all resize-y select-auto"
                            style={{ lineHeight: '1.6' }}
                        />
                    </div>

                    {generatedText && (
                        <p className="text-xs text-gray-400 mt-3 text-center">
                            Anda dapat mengubah teks secara manual di atas jika ada singkatan yang kurang sesuai sebelum disalin.
                        </p>
                    )}
                </div>
            </div>
        </div>
    )
}

export default InputKTP

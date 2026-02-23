import { useCallback } from 'react'
import { useDropzone } from 'react-dropzone'
import { HiOutlineCloudUpload, HiOutlinePhotograph } from 'react-icons/hi'

function ImageDropzone({ onFileSelect, preview }) {
    const onDrop = useCallback(
        (acceptedFiles) => {
            if (acceptedFiles.length > 0) {
                onFileSelect(acceptedFiles[0])
            }
        },
        [onFileSelect]
    )

    const { getRootProps, getInputProps, isDragActive } = useDropzone({
        onDrop,
        accept: {
            'image/jpeg': ['.jpg', '.jpeg'],
            'image/png': ['.png'],
            'image/bmp': ['.bmp'],
        },
        maxFiles: 1,
        maxSize: 10 * 1024 * 1024, // 10MB
    })

    return (
        <div
            {...getRootProps()}
            className={`relative cursor-pointer rounded-2xl border-2 border-dashed transition-all duration-300 ease-in-out overflow-hidden ${isDragActive
                ? 'border-primary-500 bg-primary-50/50 scale-[1.01]'
                : preview
                    ? 'border-accent-400 bg-accent-50/30'
                    : 'border-gray-300 bg-gray-50/50 hover:border-primary-400 hover:bg-primary-50/30'
                }`}
        >
            <input {...getInputProps()} />

            {preview ? (
                <div className="relative group w-full h-[300px]">
                    <img
                        src={preview}
                        alt="Preview KTP"
                        className="w-full h-full object-cover"
                    />
                    <div className="absolute inset-0 bg-black/40 opacity-0 group-hover:opacity-100 transition-opacity duration-300 flex items-center justify-center">
                        <div className="text-white text-center">
                            <HiOutlinePhotograph className="w-8 h-8 mx-auto mb-2" />
                            <p className="text-sm font-medium">Klik atau drag untuk ganti gambar</p>
                        </div>
                    </div>
                </div>
            ) : (
                <div className="flex flex-col items-center justify-center py-12 px-6">
                    <div className="w-16 h-16 bg-primary-100 rounded-2xl flex items-center justify-center mb-4">
                        <HiOutlineCloudUpload className="w-8 h-8 text-primary-600" />
                    </div>
                    <p className="text-base font-semibold text-gray-700 mb-1">
                        {isDragActive ? 'Lepas file di sini...' : 'Upload Foto KTP'}
                    </p>
                    <p className="text-sm text-gray-400">
                        Drag & drop atau klik untuk memilih file
                    </p>
                    <p className="text-xs text-gray-300 mt-2">
                        JPG, PNG, BMP • Maks. 10MB
                    </p>
                </div>
            )}
        </div>
    )
}

export default ImageDropzone

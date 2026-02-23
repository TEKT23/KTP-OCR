import axios from 'axios'

// Direct access to Vite environment variables
const BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080/api'

// Centralized axios instance with default config
export const apiClient = axios.create({
    baseURL: BASE_URL,
    headers: {
        'Content-Type': 'application/json',
    },
})

// Add response interceptor for consistent error handling (optional but good practice)
apiClient.interceptors.response.use(
    (response) => {
        // You can centralize successful response unpack here if backend always returns { data: ... }
        return response.data
    },
    (error) => {
        // Centralized error logging
        console.error('API Error:', error.response?.data || error.message)
        return Promise.reject(error)
    }
)


// ==========================================
// OCR SCANNING ENDPOINTS
// ==========================================
export const scanKTP = async (file) => {
    const formData = new FormData()
    formData.append('file', file)

    const response = await apiClient.post('/ocr/scan', formData, {
        headers: { 'Content-Type': 'multipart/form-data' },
        timeout: 60000, // 60s timeout for OCR processing
    })
    return response
}

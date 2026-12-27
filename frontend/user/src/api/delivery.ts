import { api } from './client'

export interface DeliveryCode {
    code: string
    received_at?: string
}

export interface DeliveryState {
    has_twofa: boolean
    twofa?: string
    phase?: string
    seconds_left?: number
    codes: DeliveryCode[]
    allow_downloads: boolean
}

export const deliveryAPI = {
    getState: (token: string) => api.get(`/public/deliveries/${encodeURIComponent(token)}`),
    openCode: (token: string) => api.post(`/public/deliveries/${encodeURIComponent(token)}/code/open`),
    closeCode: (token: string) => api.post(`/public/deliveries/${encodeURIComponent(token)}/code/close`),
    download: (token: string, format: string) => api.get(`/public/deliveries/${encodeURIComponent(token)}/files`, {
        params: { format },
        blob: true,
    }),
}

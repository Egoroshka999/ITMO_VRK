import { CommonModule } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { Component, ElementRef, OnDestroy, ViewChild } from '@angular/core';
import { firstValueFrom } from 'rxjs';

interface PharmacyProfile {
    id: number;
    name: string;
    phone: string;
    email: string;
    balance: number;
}

interface OrderItem {
    id: number;
    product_id: number;
    product_name: string;
    requires_prescription: boolean;
    quantity: number;
    unit_amount: number;
    line_amount: number;
    prescription_status: string;
    prescription_comment: string;
    prescription?: Prescription;
}

interface PharmacyOrder {
    id: number;
    status: string;
    pharmacy_name: string;
    pharmacy_address: string;
    total_amount: number;
    created_at: string;
    items: OrderItem[];
}

interface Prescription {
    id: string;
    product_id: number;
    gtin: string;
    status: string;
}

@Component({
    selector: 'app-root',
    standalone: true,
    imports: [CommonModule],
    templateUrl: './app.component.html',
    styleUrl: './app.component.css'
})
export class AppComponent implements OnDestroy {
    @ViewChild('video') video?: ElementRef<HTMLVideoElement>;
    @ViewChild('canvas') canvas?: ElementRef<HTMLCanvasElement>;

    private readonly apiBase = 'http://localhost:8080/api/v1';
    private stream?: MediaStream;
    capturedPhotoUrl = '';

    profile?: PharmacyProfile;
    orders: PharmacyOrder[] = [];
    activeIndex = 0;
    cameraOn = false;
    loading = false;
    loadingText = '';
    prescriptionsLoaded = false;
    confirmationOpen = false;
    error = '';
    notice = '';

    constructor(private http: HttpClient) { }

    ngOnDestroy() {
        this.clearCapturedPhoto();
        this.stopCamera();
    }

    get activeOrder(): PharmacyOrder | undefined {
        return this.orders[this.activeIndex];
    }

    async startCamera() {
        if (this.loading) return;
        this.error = '';
        try {
            this.stream = await navigator.mediaDevices.getUserMedia({
                video: { facingMode: 'user', width: 960, height: 1280 },
                audio: false
            });
            this.cameraOn = true;
            await this.attachStreamToVideo();
        } catch {
            this.error = 'Не удалось открыть камеру';
        }
    }

    async capture() {
        if (this.loading) return;
        if (this.capturedPhotoUrl) {
            this.resetClient();
            return;
        }
        if (!this.cameraOn) {
            await this.startCamera();
            return;
        }
        const video = this.video?.nativeElement;
        const canvas = this.canvas?.nativeElement;
        if (!video || !canvas) return;

        this.setLoading('Распознаем клиента');
        this.error = '';
        this.notice = '';
        try {
            await this.waitForVideoFrame(video);

            canvas.width = video.videoWidth || 720;
            canvas.height = video.videoHeight || 960;
            const context = canvas.getContext('2d');
            if (!context) {
                throw new Error('Не удалось подготовить камеру');
            }
            context.drawImage(video, 0, 0, canvas.width, canvas.height);

            const blob = await this.canvasToBlob(canvas);
            this.setCapturedPhoto(blob);
            await this.identify(blob);
        } catch (err) {
            this.error = this.apiErrorMessage(err, 'Не удалось распознать клиента');
        } finally {
            this.clearLoading();
        }
    }

    async identify(blob: Blob) {
        const formData = new FormData();
        formData.append('face_photo', blob, 'face.jpg');
        const response = await firstValueFrom(
            this.http.post<{ profile: PharmacyProfile; orders: PharmacyOrder[] }>(`${this.apiBase}/pharmacy/identify`, formData)
        );
        this.profile = response.profile;
        this.orders = response.orders ?? [];
        this.activeIndex = 0;
        this.prescriptionsLoaded = false;
        this.notice = this.orders.length ? 'Клиент найден' : 'Клиент найден, активных заказов нет';
    }

    select(index: number) {
        this.activeIndex = index;
    }

    async loadPrescriptions() {
        if (!this.profile || this.loading) return;
        this.setLoading('Получаем рецепты');
        this.error = '';
        try {
            const response = await firstValueFrom(
                this.http.get<{ prescriptions: Prescription[] }>(`${this.apiBase}/pharmacy/profiles/${this.profile.id}/prescriptions`)
            );
            const byProduct = new Map((response.prescriptions ?? []).map((item) => [item.product_id, item]));
            this.orders = this.orders.map((order) => ({
                ...order,
                items: order.items.map((item) => ({
                    ...item,
                    prescription: byProduct.get(item.product_id)
                }))
            }));
            this.prescriptionsLoaded = true;
        } catch (err) {
            this.error = this.apiErrorMessage(err, 'Не удалось получить электронные рецепты');
        } finally {
            this.clearLoading();
        }
    }

    issue() {
        if (!this.activeOrder || this.issueDisabled()) return;
        this.confirmationOpen = true;
    }

    async confirmIssue() {
        const order = this.activeOrder;
        if (!order || this.loading) return;

        this.setLoading('Отмечаем выдачу');
        this.confirmationOpen = false;
        this.error = '';
        const electronic = order.items
            .filter((item) => item.prescription)
            .map((item) => ({
                prescription_id: item.prescription!.id,
                product_id: item.product_id,
                gtin: item.prescription!.gtin
            }));
        const paper = this.missingPrescriptionItems().map((item) => item.product_id);

        try {
            const response = await firstValueFrom(
                this.http.post<{ profile: PharmacyProfile; orders: PharmacyOrder[] }>(
                    `${this.apiBase}/pharmacy/orders/${order.id}/dispense`,
                    { electronic_prescriptions: electronic, paper_product_ids: paper }
                )
            );
            this.profile = response.profile;
            this.orders = response.orders ?? [];
            this.activeIndex = 0;
            this.prescriptionsLoaded = false;
            this.notice = 'Заказ выдан';
        } catch (err) {
            this.error = this.apiErrorMessage(err, 'Не удалось отметить выдачу заказа');
        } finally {
            this.clearLoading();
        }
    }

    resetClient() {
        if (this.loading) return;
        this.clearCapturedPhoto();
        this.profile = undefined;
        this.orders = [];
        this.activeIndex = 0;
        this.prescriptionsLoaded = false;
        this.confirmationOpen = false;
        this.error = '';
        this.notice = '';
    }

    closeConfirmation() {
        if (this.loading) return;
        this.confirmationOpen = false;
    }

    issueDisabled() {
        const order = this.activeOrder;
        return !order || (this.hasPrescriptionItems(order) && !this.prescriptionsLoaded) || this.loading;
    }

    hasPrescriptionItems(order: PharmacyOrder) {
        return order.items.some((item) => item.requires_prescription);
    }

    missingPrescriptionItems() {
        const order = this.activeOrder;
        if (!order) return [];
        return order.items.filter((item) => item.requires_prescription && !item.prescription);
    }

    foundPrescriptionItems() {
        const order = this.activeOrder;
        if (!order) return [];
        return order.items.filter((item) => item.requires_prescription && item.prescription);
    }

    nonPrescriptionItems() {
        const order = this.activeOrder;
        if (!order) return [];
        return order.items.filter((item) => !item.requires_prescription);
    }

    formatMoney(value: number) {
        return `${Math.round((value || 0) / 100)} ₽`;
    }

    private stopCamera() {
        this.stream?.getTracks().forEach((track) => track.stop());
        this.stream = undefined;
    }

    private setCapturedPhoto(blob: Blob) {
        this.clearCapturedPhoto();
        this.capturedPhotoUrl = URL.createObjectURL(blob);
    }

    private clearCapturedPhoto() {
        if (this.capturedPhotoUrl) {
            URL.revokeObjectURL(this.capturedPhotoUrl);
            this.capturedPhotoUrl = '';
        }
    }

    private setLoading(text: string) {
        this.loadingText = text;
        this.loading = true;
    }

    private clearLoading() {
        this.loading = false;
        this.loadingText = '';
    }

    private async attachStreamToVideo() {
        const video = this.video?.nativeElement;
        if (!video || !this.stream) return;
        video.srcObject = this.stream;
        await video.play();
    }

    private waitForVideoFrame(video: HTMLVideoElement) {
        if (video.videoWidth > 0 && video.videoHeight > 0) {
            return Promise.resolve();
        }

        return new Promise<void>((resolve) => {
            const done = () => resolve();
            video.addEventListener('loadedmetadata', done, { once: true });
            window.setTimeout(done, 500);
        });
    }

    private canvasToBlob(canvas: HTMLCanvasElement) {
        return new Promise<Blob>((resolve, reject) => {
            canvas.toBlob((blob) => {
                if (blob) {
                    resolve(blob);
                } else {
                    reject(new Error('Не удалось сделать фото'));
                }
            }, 'image/jpeg', 0.92);
        });
    }

    private apiErrorMessage(err: any, fallback: string) {
        const details = err?.error?.details;
        if (details && typeof details === 'object') {
            const first = Object.values(details)[0];
            if (first) return String(first);
        }
        return err?.error?.message || err?.message || fallback;
    }
}

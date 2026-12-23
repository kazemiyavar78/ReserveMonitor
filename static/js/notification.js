/**
 * Push Notification Manager
 * فایل: /static/js/notification.js
 * 
 * این فایل تمام عملیات مربوط به Push Notification را مدیریت می‌کند
 */

class PushNotificationManager {
    constructor() {
        this.vapidPublicKey = null;
        this.swRegistration = null;
        this.subscription = null;
        this.isSupported = this.checkSupport();
    }

    /**
     * بررسی پشتیبانی مرورگر
     */
    checkSupport() {
        const supported = 
            'serviceWorker' in navigator &&
            'PushManager' in window &&
            'Notification' in window;
        
        if (!supported) {
            console.warn('[Push] مرورگر از Push Notification پشتیبانی نمی‌کند');
        }
        
        return supported;
    }

    /**
     * دریافت VAPID Public Key از سرور
     */
    async getVAPIDKey() {
        if (this.vapidPublicKey) {
            return this.vapidPublicKey;
        }

        try {
            const response = await fetch('/api/notifications/vapid-key');
            if (!response.ok) {
                throw new Error('Failed to fetch VAPID key');
            }
            
            const data = await response.json();
            this.vapidPublicKey = data.publicKey;
            return this.vapidPublicKey;
        } catch (error) {
            console.error('[Push] Error fetching VAPID key:', error);
            throw error;
        }
    }

    /**
     * تبدیل Base64 به Uint8Array
     */
    urlBase64ToUint8Array(base64String) {
        const padding = '='.repeat((4 - base64String.length % 4) % 4);
        const base64 = (base64String + padding)
            .replace(/\-/g, '+')
            .replace(/_/g, '/');

        const rawData = window.atob(base64);
        const outputArray = new Uint8Array(rawData.length);

        for (let i = 0; i < rawData.length; ++i) {
            outputArray[i] = rawData.charCodeAt(i);
        }
        return outputArray;
    }

    /**
     * ثبت Service Worker
     */
    async registerServiceWorker() {
        if (!this.isSupported) {
            throw new Error('Push notifications not supported');
        }

        try {
            this.swRegistration = await navigator.serviceWorker.register('/sw.js', {
                scope: '/'
            });
            
            console.log('[Push] Service Worker registered:', this.swRegistration.scope);
            
            // منتظر فعال شدن
            await navigator.serviceWorker.ready;
            
            return this.swRegistration;
        } catch (error) {
            console.error('[Push] Service Worker registration failed:', error);
            throw error;
        }
    }

    /**
     * درخواست مجوز اعلان
     */
    async requestPermission() {
        if (!this.isSupported) {
            throw new Error('Push notifications not supported');
        }

        const currentPermission = Notification.permission;
        
        if (currentPermission === 'granted') {
            return 'granted';
        }
        
        if (currentPermission === 'denied') {
            throw new Error('اجازه اعلان قبلاً رد شده است. لطفاً از تنظیمات مرورگر فعال کنید.');
        }

        const permission = await Notification.requestPermission();
        
        if (permission !== 'granted') {
            throw new Error('اجازه اعلان داده نشد');
        }
        
        return permission;
    }

    /**
     * بررسی وضعیت subscription فعلی
     */
    async getSubscription() {
        if (!this.swRegistration) {
            await this.registerServiceWorker();
        }

        this.subscription = await this.swRegistration.pushManager.getSubscription();
        return this.subscription;
    }

    /**
     * Subscribe کردن به Push Notifications
     */
    async subscribe() {
        try {
            // 1. ثبت Service Worker
            if (!this.swRegistration) {
                await this.registerServiceWorker();
            }

            // 2. درخواست مجوز
            await this.requestPermission();

            // 3. دریافت VAPID key
            const vapidKey = await this.getVAPIDKey();

            // 4. چک کردن subscription موجود
            let subscription = await this.swRegistration.pushManager.getSubscription();

            // 5. اگر subscription ندارد، ایجاد کن
            if (!subscription) {
                subscription = await this.swRegistration.pushManager.subscribe({
                    userVisibleOnly: true,
                    applicationServerKey: this.urlBase64ToUint8Array(vapidKey)
                });
                console.log('[Push] New subscription created');
            }

            this.subscription = subscription;

            // 6. ارسال به سرور
            await this.sendSubscriptionToServer(subscription);

            return subscription;
        } catch (error) {
            console.error('[Push] Subscribe error:', error);
            throw error;
        }
    }

    /**
     * ارسال subscription به سرور
     */
    async sendSubscriptionToServer(subscription) {
        const response = await fetch('/api/notifications/subscribe', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify(subscription),
        });

        if (!response.ok) {
            const error = await response.json();
            throw new Error(error.error || 'Failed to save subscription');
        }

        const data = await response.json();
        console.log('[Push] Subscription saved to server:', data);
        return data;
    }

    /**
     * Unsubscribe کردن
     */
    async unsubscribe() {
        try {
            const subscription = await this.getSubscription();

            if (subscription) {
                // 1. Unsubscribe از browser
                await subscription.unsubscribe();

                // 2. حذف از سرور
                await fetch('/api/notifications/unsubscribe', {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/json',
                    },
                    body: JSON.stringify({
                        endpoint: subscription.endpoint
                    }),
                });

                this.subscription = null;
                console.log('[Push] Unsubscribed successfully');
            }

            return true;
        } catch (error) {
            console.error('[Push] Unsubscribe error:', error);
            throw error;
        }
    }

    /**
     * بررسی وضعیت subscribe بودن
     */
    async isSubscribed() {
        const subscription = await this.getSubscription();
        return !!subscription;
    }

    /**
     * دریافت وضعیت permission
     */
    getPermissionStatus() {
        if (!this.isSupported) {
            return 'unsupported';
        }
        return Notification.permission;
    }

    /**
     * ارسال اعلان تست
     */
    async sendTestNotification() {
        const response = await fetch('/api/notifications/test', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
        });

        if (!response.ok) {
            const error = await response.json();
            throw new Error(error.error || 'Failed to send test notification');
        }

        return await response.json();
    }

    /**
     * ارسال اعلان سفارشی
     */
    async sendNotification(payload) {
        const response = await fetch('/api/notifications/send', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify(payload),
        });

        if (!response.ok) {
            const error = await response.json();
            throw new Error(error.error || 'Failed to send notification');
        }

        return await response.json();
    }

    /**
     * دریافت لیست subscriptions
     */
    async getSubscriptions() {
            const response = await fetch('/api/notifications/subscriptions');
        
        if (!response.ok) {
            throw new Error('Failed to fetch subscriptions');
        }

        return await response.json();
    }

    /**
     * نمایش اعلان محلی (برای تست)
     */
    showLocalNotification(title, options = {}) {
        if (this.getPermissionStatus() !== 'granted') {
            console.warn('[Push] Permission not granted for local notification');
            return;
        }

        if (this.swRegistration) {
            this.swRegistration.showNotification(title, {
                icon: '/static/icon-192.png',
                badge: '/static/icon-192.png',
                vibrate: [200, 100, 200],
                ...options
            });
        }
    }
}

// ═══════════════════════════════════════════════════════════════
// Global Instance
// ═══════════════════════════════════════════════════════════════

// ایجاد instance سراسری
window.pushManager = new PushNotificationManager();

// ═══════════════════════════════════════════════════════════════
// Auto Initialize
// ═══════════════════════════════════════════════════════════════

document.addEventListener('DOMContentLoaded', async () => {
    if (!window.pushManager.isSupported) {
        console.log('[Push] Push notifications not supported');
        return;
    }

    try {
        // ثبت Service Worker
        await window.pushManager.registerServiceWorker();
        console.log('[Push] Service Worker ready');

        // چک کردن وضعیت فعلی
        const isSubscribed = await window.pushManager.isSubscribed();
        console.log('[Push] Is subscribed:', isSubscribed);

    } catch (error) {
        console.error('[Push] Initialization error:', error);
    }
});

// ═══════════════════════════════════════════════════════════════
// Helper Functions for HTML usage
// ═══════════════════════════════════════════════════════════════

/**
 * فعال‌سازی اعلان‌ها (برای استفاده در onclick)
 */
async function enablePushNotifications() {
    try {
        await window.pushManager.subscribe();
        alert('اعلان‌ها با موفقیت فعال شدند!');
        return true;
    } catch (error) {
        alert('خطا: ' + error.message);
        return false;
    }
}

/**
 * غیرفعال‌سازی اعلان‌ها
 */
async function disablePushNotifications() {
    try {
        await window.pushManager.unsubscribe();
        alert('اعلان‌ها غیرفعال شدند');
        return true;
    } catch (error) {
        alert('خطا: ' + error.message);
        return false;
    }
}

/**
 * ارسال اعلان تست
 */
async function sendTestPushNotification() {
    try {
        const result = await window.pushManager.sendTestNotification();
        alert('اعلان تست ارسال شد!');
        return result;
    } catch (error) {
        alert('خطا: ' + error.message);
        return null;
    }
}

// Export for module usage
if (typeof module !== 'undefined' && module.exports) {
    module.exports = { PushNotificationManager };
}

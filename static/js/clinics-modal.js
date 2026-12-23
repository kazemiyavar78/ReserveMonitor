/**
 * فروشگاه Alpine و مودال ویرایش کلینیک؛ بدون inline در قالب.
 * باید قبل از Alpine لود شود تا در رویداد alpine:init ثبت گردد.
 */
(function () {
    'use strict';

    document.addEventListener('alpine:init', function () {
        // فروشگاه سراسری برای باز/بسته کردن مودال‌ها
        Alpine.store('modal', {
            openModals: new Set(),
            open: function (id) {
                this.openModals.add(id);
                document.body.style.overflow = 'hidden';
            },
            close: function (id) {
                this.openModals.delete(id);
                if (this.openModals.size === 0) document.body.style.overflow = 'auto';
            },
            isOpen: function (id) {
                return this.openModals.has(id);
            },
            closeAll: function () {
                this.openModals.forEach(function (id) { this.close(id); }.bind(this));
                this.openModals.clear();
            },
            openEditClinic: function (data) {
                window.dispatchEvent(new CustomEvent('edit-clinic', { detail: data }));
                this.open('editClinicModal');
            }
        });

        // داده و متدهای مودال ویرایش کلینیک (فرم عادی + بخش حساس با ۲FA)
        Alpine.data('editClinicModal', function () {
            return {
                clinicData: {
                    id: 0,
                    code: '',
                    name: '',
                    address: '',
                    phone: '',
                    status: '',
                    description: '',
                    organization_id: 0,
                    economic_id: 0,
                    national_id: 0,
                    post_id: 0,
                    start_date: '',
                    tags: []
                },
                selectedTags: [],
                newTagName: '',
                sensitiveStep: 'none',
                twofaCode: '',
                save2faCode: '',
                sensitiveError: '',
                sensitiveData: {
                    server_name: '',
                    server_ip: '',
                    instance_name: '',
                    sql_port: 1433,
                    sql_user: '',
                    sql_password: '',
                    public_key: ''
                },

                init: function () {
                    var self = this;
                    window.addEventListener('edit-clinic', function (event) {
                        var data = event.detail;
                        self.clinicData = {
                            id: data.id,
                            code: data.code || '',
                            name: data.name || '',
                            address: data.address || '',
                            phone: data.phone || '',
                            status: data.status || '',
                            description: data.description || '',
                            organization_id: data.organization_id || 0,
                            economic_id: data.economic_id || 0,
                            national_id: data.national_id || 0,
                            post_id: data.post_id || 0,
                            start_date: data.start_date || '',
                            tags: data.tags || []
                        };
                        self.selectedTags = Array.isArray(data.tags) ? data.tags : [];
                        self.sensitiveStep = 'none';
                        self.sensitiveError = '';
                        self.twofaCode = '';
                        self.save2faCode = '';
                        var form = document.getElementById('editClinicForm');
                        if (form) {
                            var url = '/clinics/' + data.id;
                            form.setAttribute('action', url);
                            form.setAttribute('hx-post', url);
                            if (window.htmx) window.htmx.process(form);
                        }
                    });
                    window.addEventListener('sensitiveSaved', function () {
                        self.sensitiveStep = 'none';
                        document.body.dispatchEvent(new CustomEvent('refreshTable'));
                    });
                },

                openSensitive: function () {
                    this.sensitiveStep = '2fa';
                    this.sensitiveError = '';
                    this.twofaCode = '';
                },

                closeSensitive: function () {
                    this.sensitiveStep = 'none';
                    this.sensitiveError = '';
                },

                verify2FA: function () {
                    var self = this;
                    this.sensitiveError = '';
                    var code = String(this.twofaCode).trim();
                    if (code.length !== 6) {
                        this.sensitiveError = 'کد ۶ رقمی را وارد کنید.';
                        return;
                    }
                    fetch('/api/clinics/verify-2fa', {
                        method: 'POST',
                        headers: { 'Content-Type': 'application/json', 'Accept': 'application/json' },
                        body: JSON.stringify({ code: code }),
                        credentials: 'same-origin'
                    })
                        .then(function (res) {
                            return res.json().catch(function () { return {}; }).then(function (data) {
                                if (!res.ok) {
                                    self.sensitiveError = data.error || 'کد دو مرحله‌ای نامعتبر است.';
                                    return Promise.reject();
                                }
                                return fetch('/api/clinics/' + self.clinicData.id + '/sensitive', { credentials: 'same-origin' });
                            });
                        })
                        .then(function (getRes) {
                            if (!getRes || !getRes.ok) {
                                self.sensitiveError = 'دریافت اطلاعات محرمانه ممکن نشد.';
                                return;
                            }
                            return getRes.json();
                        })
                        .then(function (sensitive) {
                            if (!sensitive) return;
                            self.sensitiveData = {
                                server_name: sensitive.server_name || '',
                                server_ip: sensitive.server_ip || '',
                                instance_name: sensitive.instance_name || '',
                                sql_port: sensitive.sql_port != null ? sensitive.sql_port : 1433,
                                sql_user: sensitive.sql_user || '',
                                sql_password: sensitive.sql_password || '',
                                public_key: sensitive.public_key || ''
                            };
                            self.sensitiveStep = 'form';
                        })
                        .catch(function () {});
                },

                /** برای ذخیره، ابتدا قدم ۲FA برای ذخیره را نمایش می‌دهد (sensitiveStep = 2fa_save). */
                requestSaveSensitive: function () {
                    this.sensitiveError = '';
                    this.save2faCode = '';
                    this.sensitiveStep = '2fa_save';
                },

                /** کد ۲FA و داده‌های محرمانه را به API می‌فرستد و پس از موفقیت مودال را می‌بندد. */
                submitSensitiveWith2FA: function () {
                    var self = this;
                    this.sensitiveError = '';
                    var code = String(this.save2faCode).trim();
                    if (code.length !== 6) {
                        this.sensitiveError = 'کد ۶ رقمی را وارد کنید.';
                        return;
                    }
                    var id = this.clinicData.id;
                    var form = new FormData();
                    form.append('code', code);
                    form.append('server_name', this.sensitiveData.server_name);
                    form.append('server_ip', this.sensitiveData.server_ip);
                    form.append('instance_name', this.sensitiveData.instance_name);
                    form.append('sql_port', String(this.sensitiveData.sql_port));
                    form.append('sql_user', this.sensitiveData.sql_user);
                    form.append('sql_password', this.sensitiveData.sql_password);
                    form.append('public_key', this.sensitiveData.public_key);
                    fetch('/api/clinics/' + id + '/sensitive', {
                        method: 'POST',
                        body: form,
                        credentials: 'same-origin',
                        headers: { 'HX-Request': 'true' }
                    })
                        .then(function (res) { return res.ok ? null : res.json().catch(function () { return {}; }); })
                        .then(function (errData) {
                            if (errData) {
                                self.sensitiveError = errData.error || 'خطا در ذخیره.';
                                return;
                            }
                            self.sensitiveStep = 'none';
                            self.save2faCode = '';
                            document.body.dispatchEvent(new CustomEvent('refreshTable'));
                        });
                },

                prepareTags: function () {
                    var el = document.getElementById('editTagsHidden');
                    if (el) el.value = this.selectedTags.join(',');
                }
            };
        });
    });
})();

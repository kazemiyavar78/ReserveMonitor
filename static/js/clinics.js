// تغییر تعداد آیتم در هر صفحه لیست کلینیک‌ها و ریدایرکت با query string
$(document).ready(function () {
    console.log("$('per_page')")
    $('#per_page').on('change', function (e) {
        const urlParams = new URLSearchParams(window.location.search);
        urlParams.set('page_size', $('#per_page').val());
        window.location.href = '/clinics?' + urlParams.toString()
        
    })
})

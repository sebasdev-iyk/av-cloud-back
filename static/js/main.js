// Funciones JavaScript para la aplicación de artículos

// Confirmación para acciones importantes
function confirmAction(message, callback) {
    if (confirm(message)) {
        callback();
    }
}

// Función para mostrar mensajes de éxito/advertencia
function showMessage(message, type = 'info') {
    // Crear un elemento de alerta
    const alertDiv = document.createElement('div');
    alertDiv.classList.add('alert', `alert-${type}`, 'alert-dismissible', 'fade', 'show');
    alertDiv.setAttribute('role', 'alert');
    alertDiv.innerHTML = `
        ${message}
        <button type="button" class="btn-close" data-bs-dismiss="alert" aria-label="Close"></button>
    `;
    
    // Insertar el mensaje en la parte superior del contenedor principal
    const container = document.querySelector('.container') || document.body;
    container.insertBefore(alertDiv, container.firstChild);
    
    // Autoeliminar después de 5 segundos
    setTimeout(() => {
        if (alertDiv.parentNode) {
            alertDiv.remove();
        }
    }, 5000);
}

// Función para manejar el previsualizado de archivos
function previewFile(input, previewId) {
    const file = input.files[0];
    if (file) {
        const reader = new FileReader();
        reader.onload = function(e) {
            const preview = document.getElementById(previewId);
            if (preview) {
                preview.innerHTML = `<p>Archivo seleccionado: ${file.name}</p>`;
            }
        }
        reader.readAsDataURL(file);
    }
}

// Función para validar formularios antes de enviar
function validateForm(formId) {
    const form = document.getElementById(formId);
    if (form) {
        return form.checkValidity();
    }
    return true;
}

// Función para mostrar loader durante operaciones
function showLoader(button, originalText) {
    button.disabled = true;
    button.innerHTML = '<span class="spinner-border spinner-border-sm" role="status" aria-hidden="true"></span> Procesando...';
    return originalText;
}

// Función para restaurar botón después del loader
function hideLoader(button, originalText) {
    button.disabled = false;
    button.innerHTML = originalText;
}

// Función para formatear fechas
function formatDate(dateString) {
    const options = { year: 'numeric', month: 'long', day: 'numeric', hour: '2-digit', minute: '2-digit' };
    return new Date(dateString).toLocaleDateString('es-ES', options);
}

// Función para formatear tamaños de archivo
function formatFileSize(bytes) {
    if (bytes === 0) return '0 Bytes';
    const k = 1024;
    const sizes = ['Bytes', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
}

// Función para añadir animación a elementos
function animateElement(element, animationClass = 'animate__animated animate__fadeIn') {
    element.classList.add(...animationClass.split(' '));
    setTimeout(() => {
        element.classList.remove(...animationClass.split(' '));
    }, 1000);
}

// Función para mostrar tooltips dinámicamente
function initializeTooltips() {
    const tooltipTriggerList = [].slice.call(document.querySelectorAll('[data-bs-toggle="tooltip"]'));
    tooltipTriggerList.map(function (tooltipTriggerEl) {
        return new bootstrap.Tooltip(tooltipTriggerEl);
    });
}

// Evento DOMContentLoaded
document.addEventListener('DOMContentLoaded', function() {
    // Añadir funcionalidad a formularios
    const forms = document.querySelectorAll('form');
    forms.forEach(form => {
        // Añadir listener para submit
        form.addEventListener('submit', function(e) {
            const submitBtn = form.querySelector('button[type="submit"]');
            
            if (!validateForm(form.id)) {
                e.preventDefault();
                showMessage('Por favor, complete todos los campos requeridos.', 'warning');
                return;
            }
            
            // Mostrar loader en botón de submit si existe
            if (submitBtn) {
                const originalText = submitBtn.innerHTML;
                showLoader(submitBtn, originalText);
                
                // Restaurar botón si hay error (por ejemplo, timeout o error de red)
                form.addEventListener('error', function() {
                    hideLoader(submitBtn, originalText);
                });
            }
        });
    });
    
    // Añadir confirmación a enlaces de eliminación u operaciones críticas
    const deleteLinks = document.querySelectorAll('[data-confirm]');
    deleteLinks.forEach(link => {
        link.addEventListener('click', function(e) {
            const message = this.getAttribute('data-confirm') || '¿Está seguro de que desea realizar esta acción?';
            if (!confirm(message)) {
                e.preventDefault();
            }
        });
    });
    
    // Añadir funcionalidad para copiar enlaces
    const copyButtons = document.querySelectorAll('[data-copy-link]');
    copyButtons.forEach(button => {
        button.addEventListener('click', function() {
            const linkToCopy = this.getAttribute('data-copy-link');
            navigator.clipboard.writeText(linkToCopy).then(function() {
                const originalText = button.innerHTML;
                button.innerHTML = '¡Copiado!';
                setTimeout(() => {
                    button.innerHTML = originalText;
                }, 2000);
            });
        });
    });
    
    // Añadir funcionalidad para búsqueda en tiempo real
    const searchInputs = document.querySelectorAll('[data-search]');
    searchInputs.forEach(input => {
        input.addEventListener('input', function() {
            const searchTerm = this.value.toLowerCase();
            const targetContainer = document.querySelector(this.getAttribute('data-search'));
            if (targetContainer) {
                const items = targetContainer.querySelectorAll('.searchable-item');
                items.forEach(item => {
                    const text = item.textContent.toLowerCase();
                    if (text.includes(searchTerm)) {
                        item.style.display = '';
                    } else {
                        item.style.display = 'none';
                    }
                });
            }
        });
    });
    
    // Inicializar tooltips
    initializeTooltips();
    
    // Añadir animación a cards cuando entran en vista
    const observerOptions = {
        root: null,
        rootMargin: '0px',
        threshold: 0.1
    };
    
    const observer = new IntersectionObserver((entries) => {
        entries.forEach(entry => {
            if (entry.isIntersecting) {
                entry.target.style.opacity = '1';
                entry.target.style.transform = 'translateY(0)';
            }
        });
    }, observerOptions);
    
    const cards = document.querySelectorAll('.card, .article-item');
    cards.forEach(card => {
        card.style.opacity = '0';
        card.style.transform = 'translateY(20px)';
        card.style.transition = 'opacity 0.5s ease, transform 0.5s ease';
        observer.observe(card);
    });
    
    // Añadir funcionalidad de scroll suave para enlaces internos
    const scrollLinks = document.querySelectorAll('a[href^="#"]');
    scrollLinks.forEach(link => {
        link.addEventListener('click', function(e) {
            e.preventDefault();
            const target = document.querySelector(this.getAttribute('href'));
            if (target) {
                target.scrollIntoView({
                    behavior: 'smooth'
                });
            }
        });
    });
    
    // Añadir funcionalidad para alternar vistas (grid/list)
    const viewToggleButtons = document.querySelectorAll('[data-toggle-view]');
    viewToggleButtons.forEach(button => {
        button.addEventListener('click', function() {
            const view = this.getAttribute('data-toggle-view');
            const container = document.querySelector(this.getAttribute('data-target'));
            if (container) {
                container.className = container.className.replace(/view-\w+/g, '');
                container.classList.add(`view-${view}`);
            }
        });
    });
});

// Función para alternar contraseñas en formularios
function togglePasswordVisibility(inputId, toggleElement) {
    const input = document.getElementById(inputId);
    const type = input.getAttribute('type') === 'password' ? 'text' : 'password';
    input.setAttribute('type', type);
    
    // Cambiar el icono del botón si es necesario
    if (toggleElement) {
        toggleElement.textContent = type === 'password' ? 'Mostrar' : 'Ocultar';
    }
}
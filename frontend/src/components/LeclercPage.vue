<script lang="ts" setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { ScapsLeclercData, DownloadCSV, GetMaxPages } from '../../wailsjs/go/main/App'
import { EventsOn, EventsOff } from '../../wailsjs/runtime/runtime'

const isLoading = ref(false)
const status = ref('')
const statusType = ref<'idle' | 'loading' | 'success' | 'error'>('idle')
const progress = ref(0)
const currentPage = ref(0)
const maxPages = ref(5)
const showDownload = ref(false)

// Get max pages from Go backend
onMounted(async () => {
  // Fetch the max pages value from Go
  try {
    const pages = await GetMaxPages()    
    maxPages.value = pages
  } catch (error) {
    console.error('Error getting max pages:', error)
  }

  // Listen for progress updates
  EventsOn('scraping:progress', () => {
    currentPage.value += 1
    progress.value = (currentPage.value / maxPages.value) * 100
  })
})

onUnmounted(() => {
  EventsOff('scraping:progress')
})

async function scratchLeclerc() {
  isLoading.value = true
  status.value = 'Starting scraper...'
  statusType.value = 'loading'
  progress.value = 0
  currentPage.value = 0
  showDownload.value = false
  
  try {
    status.value = 'Successfully scraped all food prices!'
    statusType.value = 'success'
    await ScapsLeclercData()
  } catch (error) {
    status.value = 'Error occurred during scraping'
    statusType.value = 'error'
  } finally {
    isLoading.value = false
        showDownload.value = true

    if (!showDownload.value) {
      if (statusType.value !== 'loading') {
        status.value = ''
        statusType.value = 'idle'
        progress.value = 0
        currentPage.value = 0
      }
    }
  }
}

async function downloadFile() {
  try {
    const path = await DownloadCSV()
    if (path) {
      status.value = 'File saved successfully at: ' + path
      statusType.value = 'success'
    } else {
      status.value = 'Download cancelled'
      statusType.value = 'idle'
    }
  } catch (error) {
    status.value = 'Error saving file'
    statusType.value = 'error'
  }
}
</script>

<template>
  <main class="container">
    <div class="card">
      <div class="card-header">
        <div class="icon-wrapper">
          <svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M3 3h18v18H3zM9 9h6M9 15h6"/>
          </svg>
        </div>
        <h1 class="title">Leclerc Price Scraper</h1>
        <p class="subtitle">Extract food prices from Leclerc website</p>
      </div>
      
      <div class="card-body">
        <button 
          class="scrape-btn" 
          @click="scratchLeclerc"
          :disabled="isLoading"
          :class="{ 'loading': isLoading }"
        >
          <span v-if="!isLoading" class="btn-content">
            <svg class="btn-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M21 12a9 9 0 11-18 0 9 9 0 0118 0z"/>
              <path d="M9 12l2 2 4-4"/>
            </svg>
            Start Scraping
          </span>
          <span v-else class="btn-content">
            <svg class="spinner" viewBox="0 0 24 24">
              <circle cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" fill="none" opacity="0.25"/>
              <path d="M12 2a10 10 0 0110 10" stroke="currentColor" stroke-width="4" fill="none" stroke-linecap="round"/>
            </svg>
            Processing...
          </span>
        </button>
        
        <!-- Progress Bar Section -->
        <transition name="fade">
          <div v-if="isLoading" class="progress-section">
            <div class="progress-info">
              <span class="progress-label">Scraping pages...</span>
              <span class="progress-counter">{{ currentPage }} / {{ maxPages }}</span>
            </div>
            <div class="progress-bar-container">
              <div class="progress-bar" :style="{ width: progress + '%' }">
                <div class="progress-shine"></div>
              </div>
            </div>
            <div class="progress-percentage">{{ Math.round(progress) }}%</div>
            <div class="estimated-time">
              <svg class="time-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <circle cx="12" cy="12" r="10"/>
                <path d="M12 6v6l4 2"/>
              </svg>
              <span>This may take several minutes...</span>
            </div>
          </div>
        </transition>
        
        <transition name="fade">
          <!-- AI Generated -->
          <div v-if="status && !isLoading" class="status" :class="statusType">
            <svg v-if="statusType === 'success'" class="status-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M20 6L9 17l-5-5"/>
            </svg>
            <svg v-else-if="statusType === 'error'" class="status-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <circle cx="12" cy="12" r="10"/>
              <line x1="15" y1="9" x2="9" y2="15"/>
              <line x1="9" y1="9" x2="15" y2="15"/>
            </svg>
            <span>{{ status }}</span>
          </div>
        </transition>

        <!-- Download Button -->
        <transition name="fade">
          <button v-if="showDownload" class="download-btn" @click="downloadFile">
            <!-- AI Generated -->
            <svg class="download-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M21 15v4a2 2 0 01-2 2H5a2 2 0 01-2-2v-4"/>
              <polyline points="7 10 12 15 17 10"/>
              <line x1="12" y1="15" x2="12" y2="3"/>
            </svg>
            Download CSV File
          </button>
        </transition>
      </div>
    </div>
    
    <div class="footer">
      <p class="footer-text">Automated price collection for better shopping decisions</p>
    </div>
  </main>
</template>

<style scoped>
  /* AI GENERATED */
* {
  box-sizing: border-box;
}

.container {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 2rem;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.card {
  background: white;
  border-radius: 20px;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.3);
  overflow: hidden;
  max-width: 500px;
  width: 100%;
  animation: slideUp 0.5s ease-out;
}

@keyframes slideUp {
  from {
    opacity: 0;
    transform: translateY(30px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.card-header {
  padding: 3rem 2rem 2rem;
  text-align: center;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
}

.icon-wrapper {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 80px;
  height: 80px;
  background: rgba(255, 255, 255, 0.2);
  backdrop-filter: blur(10px);
  border-radius: 20px;
  margin-bottom: 1.5rem;
}

.icon {
  width: 40px;
  height: 40px;
  color: white;
}

.title {
  margin: 0 0 0.5rem;
  font-size: 2rem;
  font-weight: 700;
  letter-spacing: -0.5px;
}

.subtitle {
  margin: 0;
  font-size: 1rem;
  opacity: 0.9;
  font-weight: 400;
}

.card-body {
  padding: 2.5rem 2rem;
}

.scrape-btn {
  width: 100%;
  padding: 1rem 2rem;
  font-size: 1.1rem;
  font-weight: 600;
  color: white;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border: none;
  border-radius: 12px;
  cursor: pointer;
  transition: all 0.3s ease;
  box-shadow: 0 4px 15px rgba(102, 126, 234, 0.4);
}

.scrape-btn:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: 0 6px 20px rgba(102, 126, 234, 0.6);
}

.scrape-btn:active:not(:disabled) {
  transform: translateY(0);
}

.scrape-btn:disabled {
  opacity: 0.8;
  cursor: not-allowed;
}

.scrape-btn.loading {
  background: linear-gradient(135deg, #8b9dc3 0%, #9270a8 100%);
}

.btn-content {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 0.5rem;
}

.btn-icon {
  width: 24px;
  height: 24px;
}

.spinner {
  width: 24px;
  height: 24px;
  animation: spin 1s linear infinite;
}

@keyframes spin {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}

/* Progress Section Styles */
.progress-section {
  margin-top: 2rem;
  animation: slideDown 0.3s ease-out;
}

.progress-info {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 0.75rem;
}

.progress-label {
  font-size: 0.95rem;
  font-weight: 600;
  color: #4a5568;
}

.progress-counter {
  font-size: 0.9rem;
  font-weight: 600;
  color: #667eea;
  background: #f0f4ff;
  padding: 0.25rem 0.75rem;
  border-radius: 20px;
}

.progress-bar-container {
  width: 100%;
  height: 12px;
  background: #e2e8f0;
  border-radius: 10px;
  overflow: hidden;
  position: relative;
  box-shadow: inset 0 2px 4px rgba(0, 0, 0, 0.1);
}

.progress-bar {
  height: 100%;
  background: linear-gradient(90deg, #667eea 0%, #764ba2 100%);
  border-radius: 10px;
  transition: width 0.5s ease;
  position: relative;
  overflow: hidden;
}

.progress-shine {
  position: absolute;
  top: 0;
  left: -100%;
  width: 100%;
  height: 100%;
  background: linear-gradient(
    90deg,
    transparent,
    rgba(255, 255, 255, 0.3),
    transparent
  );
  animation: shine 2s infinite;
}

@keyframes shine {
  0% {
    left: -100%;
  }
  100% {
    left: 100%;
  }
}

.progress-percentage {
  text-align: center;
  margin-top: 0.75rem;
  font-size: 1.5rem;
  font-weight: 700;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.estimated-time {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 0.5rem;
  margin-top: 1rem;
  padding: 0.75rem;
  background: #fef3c7;
  border-radius: 8px;
  color: #92400e;
  font-size: 0.9rem;
  font-weight: 500;
}

.time-icon {
  width: 18px;
  height: 18px;
}

@keyframes slideDown {
  from {
    opacity: 0;
    transform: translateY(-10px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.status {
  margin-top: 1.5rem;
  padding: 1rem 1.5rem;
  border-radius: 12px;
  display: flex;
  align-items: center;
  gap: 0.75rem;
  font-weight: 500;
  animation: slideDown 0.3s ease-out;
}

.status.success {
  background: #e8f5e9;
  color: #2e7d32;
  border: 2px solid #c8e6c9;
}

.status.error {
  background: #ffebee;
  color: #c62828;
  border: 2px solid #ffcdd2;
}

.status-icon {
  width: 24px;
  height: 24px;
  flex-shrink: 0;
}

.footer {
  margin-top: 2rem;
  text-align: center;
}

.footer-text {
  color: white;
  font-size: 0.9rem;
  opacity: 0.9;
  margin: 0;
}

.fade-enter-active, .fade-leave-active {
  transition: opacity 0.3s ease;
}

.fade-enter-from, .fade-leave-to {
  opacity: 0;
}

.download-btn {
  width: 100%;
  margin-top: 1.5rem;
  padding: 1rem 2rem;
  font-size: 1rem;
  font-weight: 600;
  color: white;
  background: linear-gradient(135deg, #10b981 0%, #059669 100%);
  border: none;
  border-radius: 12px;
  cursor: pointer;
  transition: all 0.3s ease;
  box-shadow: 0 4px 15px rgba(16, 185, 129, 0.4);
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 0.5rem;
  animation: slideDown 0.3s ease-out;
}

.download-btn:hover {
  transform: translateY(-2px);
  box-shadow: 0 6px 20px rgba(16, 185, 129, 0.6);
}

.download-btn:active {
  transform: translateY(0);
}

.download-icon {
  width: 20px;
  height: 20px;
}
</style>
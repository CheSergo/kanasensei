import AppAbout from '@/components/About.vue'
import AppHome from '@/components/Home.vue'
import AppLearn from '@/components/Learn.vue'
import AppPracticeHub from '@/components/PracticeHub.vue'
import AppPractice from '@/components/Practice.vue'
import AppBrowseWords from '@/components/BrowseWords.vue'
import AppDictionary from '@/components/Dictionary.vue'
import AppDictionaryCollectionDetail from '@/components/dictionary/DictionaryCollectionDetail.vue'
import AppWordTypingPractice from '@/components/WordTypingPractice.vue'
import AppTrainingHiragana from '@/components/TrainingHiragana.vue'
import AppTrainingKatakana from '@/components/TrainingKatakana.vue'
import AppProfileView from '@/components/ProfileView.vue'
import AppActivateAccount from '@/components/ActivateAccount.vue'
import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      component: AppHome,
    },
    {
      path: '/about',
      component: AppAbout,
    },
    {
      path: '/learn',
      component: AppLearn,
    },
    {
      path: '/words/browse',
      component: AppBrowseWords,
    },
    {
      path: '/dictionary',
      component: AppDictionary,
    },
    {
      path: '/dictionary/collections/:id',
      name: 'dictionary-collection',
      component: AppDictionaryCollectionDetail,
    },
    {
      path: '/practice',
      component: AppPracticeHub,
    },
    {
      path: '/practice/kana',
      component: AppPractice,
    },
    {
      path: '/practice/vocabulary',
      component: AppWordTypingPractice,
    },
    {
      path: '/practice/words',
      redirect: '/practice/vocabulary',
    },
    {
      path: '/training/hiragana',
      component: AppTrainingHiragana,
    },
    {
      path: '/training/katakana',
      component: AppTrainingKatakana,
    },
    {
      path: '/profile',
      component: AppProfileView,
    },
    {
      path: '/activate',
      component: AppActivateAccount,
    },
  ],
})

export default router

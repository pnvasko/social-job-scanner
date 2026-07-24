import prescreenRoutes from '@/views/prescreen/routes'
import channelsRoutes from '@/views/channels/routes'
import errorRoutes from '@/views/errors/routes'

const generalAcl = ['user']
const general403 = 'Error403'

const appRoutes = {
  path: '/',
  component: () => import('@/layouts/DefaultLayouts'),
  meta: { availableui: generalAcl, forbiddenRedirect: general403 },
  children: [
    {
      path: '',
      name: 'Index',
      redirect: { name: 'Prescreen' },
    },
    ...channelsRoutes,
    ...prescreenRoutes,
  ],
}

const notFoundRoute = {
  path: '/:pathMatch(.*)*',
  name: 'NotFound',
  redirect: { name: 'Error404' },
}

export default [appRoutes, errorRoutes, notFoundRoute]

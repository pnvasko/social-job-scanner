let generalAcl = ['guest']
let general403 = 'Error403'

const moduleRoutes = {
  path: '/errors',
  name: 'Errors',
  component: () => import('@/layouts/PublicDefaultLayouts'),
  meta: { availableui: generalAcl, forbiddenRedirect: general403 },
  redirect: '/errors/404',
  children: [
    {
      path: '403',
      name: 'Error403',
      component: () => import('./403'),
      meta: { availableui: generalAcl, forbiddenRedirect: general403 },
    },
    {
      path: '404',
      name: 'Error404',
      component: () => import('./404'),
      meta: { availableui: generalAcl, forbiddenRedirect: general403 },
    },
  ],
}

export default moduleRoutes

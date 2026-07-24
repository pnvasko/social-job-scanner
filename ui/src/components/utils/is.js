import { unref } from 'vue'

export function isBool(d) {
  return typeof d === 'boolean'
}

export function isNumber(d) {
  return typeof d === 'number' && Number(d) === d
}

export function isString(s) {
  return s !== null && typeof s === 'string'
}

export function isStringNotEmpty(s) {
  return isString(s) && s !== ''
}

export function isJsonString(s) {
  if (!isString(s)) {
    return false
  }
  try {
    JSON.parse(s)
  } catch (e) {
    return false
  }
  return true
}

export function isArray(v) {
  return v !== null && Array.isArray(v) === true
}

export function isArrayNotEmpty(v) {
  return isArray(v) && v.length > 0
}

export function isObject(v) {
  return v !== null && typeof v === 'object' && Array.isArray(v) !== true
}

export function isObjectStringNotEmpty(key, data) {
  return isObject(data) && key in data && `${data[key]}` !== '' && isString(data[key])
}

export function isRefObject(v) {
  return isObject(v) && 'value' in v
}

export function isFunction(f) {
  return f !== null && typeof f === 'function'
}

export function isNotEmpty(value) {
  return typeof value !== 'undefined' && value !== void 0 && value !== null && value !== ''
}

export function isTruthy(prop) {
  prop = unref(prop)
  return Boolean(isFunction(prop) ? prop() : prop)
}

export function isPromise(object) {
  return isObject(object) && isFunction(object.then)
}

export function isRouteRequiresAuth(to) {
  return to !== null && typeof to === 'object' && 'meta' in to && 'requiresAuth' in to.meta && to.meta.requiresAuth
}

export function isRouteMiddleware(to) {
  return to !== null && typeof to === 'object' && 'meta' in to && 'middleware' in to.meta && to.meta.middleware
}

export function isText(file) {
  return file && file.type.indexOf('text') !== -1
}

export function isImage(file) {
  // file.type.toUpperCase().startsWith('IMAGE')
  return file && !!file.type.match(/image((?!vnd).)*$/i)
}

export function isVideo(file) {
  return file && file.type.indexOf('video') !== -1
}

export function isAudio(file) {
  return file && file.type.indexOf('audio') !== -1
}

export function isNaN(val) {
  return Number.isNaN(val)
}

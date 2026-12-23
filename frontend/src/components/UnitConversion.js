const unitConversion = ( byteInt = 0 ) => {
  if ( typeof byteInt !== 'number' ) return byteInt
  let temp = byteInt
  let count = 0
  let flag = 'B'
  while ( temp > 1024 ) {
    temp /= 1024
    count++
  }
  switch ( count ) {
    case 1:
      flag = 'K'
      break
    case 2:
      flag = 'M'
      break
    case 3:
      flag = 'G'
      break
    case 4:
      flag = 'T'
      break
    case 5:
      flag = 'P'
      break
    case 6:
      flag = 'E'
      break
  }
  return `${temp.toFixed( 2 )}${flag}`
}

export { unitConversion }
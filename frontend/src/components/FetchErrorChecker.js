const CommonChecker = async ({ data, message, status }, push ) => {
  if ( status === 401 || [ 'Invalid Authorization', 'Authorization Request' ].includes( data ) ) return push( '/auth' )
  if ( typeof data === 'string' ) throw( data )
  throw( message )
}

export { CommonChecker }